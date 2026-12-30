package p10

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p9"
	"unsafe"
)

func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, fV, b, b8, g, h, i, k, l, o, p, s, v, aS, bp, bq int32
	var br, b9, ca, cb, bs, a8, fW, fX, fY, fZ, x, f0, a9, cc, cd, f1 int32
	var ce, f2, cf, cg, f3, Q, E, f4, ch, f5, ci, cj, f6, f7, f8, ck int32
	var f9, cl, cm, ga, gb, gc, bt, cn, bu, au, gd, co, cp, cq, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, cr, cs, gp, gq, ct, bv, bw, a3 int32
	var cu, gr, gs, cv, gt, cw, gu, cx, cy, d, e, c, f, cz, gv, gw int32
	var gx, gy, cA, cB, bx, ba, gz, gA, gB, gC, bb, gD, gE, bc, cC, cD int32
	var cE, bd, gF, gG, cF, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, cG, cH, by, be, gV, gW, gX, gY, bf, gZ, g0, bg, cI int32
	var cJ, cK, bh, g1, g2, cL, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, cM, am, av, hf, hg, X, hh, hi, hj, hk, bz, aT, aw, hl int32
	var hm, hn, cN, ho, hp, hq, hr, ap, hs, ht, hu, hv, j, ax, bA, cO int32
	var V, Y, hw, hx, hy, hz, hA, bB, aU, ay, hB, hC, hD, cP, hE, hF int32
	var hG, hH, an, bi, hI, hJ, hK, n, hL, hM, hN, cQ, cR, hO, hP, hQ int32
	var cS, cT, hR, hS, hT, hU, bC, hV, hW, hX, bD, R, az, bE, aV, aA int32
	var hY, hZ, h0, cU, h1, h2, h3, h4, F, bF, aq, aB, h5, h6, h7, cV int32
	var h8, h9, ia, ib, Z, cW, cX, ic, q, r, B, S, id, ie, ig, ih int32
	var cY, bG, aC, aW, cZ, bH, ii, ij, ik, c0, il, im, in, io, t, bI int32
	var aD, aX, ip, iq, ir, c1, is, it, iu, iv, a4, u, c2, c3, iw, a5 int32
	var aY, ix, ar, c4, c5, iy, bj, bJ, C, aa, bK, iz, iA, c6, bL, aZ int32
	var aE, c7, c8, bM, iB, iC, iD, iE, iF, iG, iH, iI, y, c9, bN, a0 int32
	var aF, da, db, bO, iJ, iK, iL, iM, iN, iO, iP, iQ, D, dc, dd, iR int32
	var z, A, de, bP, a1, aG, ao, df, dg, bQ, iS, iT, iU, iV, iW, iX int32
	var iY, T, iZ, bR, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var dh, jc, jd, bS, je, jf, jg, G, H, I, J, K, L, N, O, jh int32
	var ji, ab, ac, ad, ae, af, ag, ah, ai, aj, di, dj, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, dk, dl, bT, dm int32
	var dn, jz, bU, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN int32
	var w, do, dp, jO, jP, dq, jQ, jR, dr, jS, jT, jU, jV, ds, dt, du int64
	var jW, dv, dw, dx, bk, jX, dy, jY, jZ, j0, dz, dA, dB, dC, j1, j2 int64
	var j3, j4, j5, j6, dD, dE, dF, dG, bV, j7, j8, j9, ka, kb, dH, dI int64
	var bW, kc, kd, ke, kf, kg, dJ, kh, ki, kj, dK, dL, kk, kl, km, kn int64
	var ko, kp, dM, dN, kq, kr, dO, dP, ks, kt, dQ, dR, ku, kv, dS, kw int64
	var kx, dT, ky, kz, dU, dV, kA, kB, dW, dX, kC, kD, bX, dY, bl, dZ int64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, aH, kP, kQ, kR, kS int64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, d0, d1 int64
	var k7, d2, k8, k9, la, lb, lc, d3, d4, ld, le, d5, lf, lg, d6, d7 int64
	var d8, d9, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, bY, aI int64
	var lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	var lJ, lK, ea, eb, lL, ec, lM, lN, lO, lP, lQ, ed, ee, lR, lS, ef int64
	var lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, eg, eh, l9, ma int64
	var mb, mc, md, me, mf, mg, mh, mi, ei, ej, mj, mk, ml, mm, mn, mo int64
	var ek, mp, mq, mr, ms, mt, el, mu, mv, mw, aJ, mx, my, mz, mA, mB int64
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, em, en, mP int64
	var eo, mQ, mR, mS, mT, mU, mV, mW, aK, mX, bZ, ep, mY, mZ, m0, m1 int64
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, as, eq, nf int64
	var ng, nh, ni, er, nj, nk, nl, nm, nn, es, no, np, nq, nr, ns, aL int64
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int64
	var nJ, nK, et, eu, nL, ev, nM, nN, nO, nP, nQ, nR, nS, b0, aM, nT int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int64
	var oa, ew, ex, ob, ey, oc, od, oe, of, og, ez, eA, oh, oi, oj, ok int64
	var eB, b1, eC, ol, om, eD, on, oo, op, oq, or, os, ot, ou, ov, ow int64
	var ox, oy, oz, oA, oB, eE, aN, eF, eG, oC, oD, oE, oF, oG, oH, oI int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY int64
	var eH, aO, eI, eJ, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int64
	var pb, pc, pd, pe, pf, pg, ph, pi, pj, eK, eL, pk, pl, pm, pn, eM int64
	var aP, eN, eO, po, eP, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz int64
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, bm, eQ, eR, pM int64
	var pN, eS, pO, eT, eU, pP, pQ, pR, pS, pT, pU, eV, eW, pV, pW, pX int64
	var pY, bn, eX, pZ, p0, eY, eZ, p1, p2, p3, p4, b2, p5, p6, p7, p8 int64
	var p9, e0, e1, e2, e3, qa, qb, qc, qd, qe, qf, e4, qg, qh, qi, qj int64
	var qk, e5, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy int64
	var qz, qA, qB, e6, e7, e8, qC, qD, qE, qF, qG, qH, qI, e9, qJ, qK int64
	var qL, qM, bo, fa, qN, qO, qP, qQ, fb, fc, qR, qS, b3, qT, qU, qV int64
	var qW, qX, qY, qZ, q0, q1, q2 int64
	var q3, q4, fd, fe, ff, b4, fg, fh, fi, fj, fk, q5, fl, fm, fn, fo float64
	var q6, fp, fq, fr, fs, q7, ft, U, q8, fu, fv, fw, q9, b5, ra, rb float64
	var a6, fx, fy, rc, fz, fA, fB, fC, rd, W, re, b6, aQ, rf, fD, rg float64
	var rh, ri, rj, at, fE, b7, ak, a2, rk, rl, rm, a7, fF, fG, rn, ro float64
	var rp, rq, rr, rs, al, rt, aR, ru, rv, fH, fI, rw, rx, fJ, fK, fL float64
	var fM, ry, rz, rA, fN, rB, fO, fP, fQ, fR, fS, fT, fU float64
	_, _, _, _, _, _, _, _, _ = gq, gr, hf, hg, hu, hw, hL, i8, jh
	P = 0
	fV = m.G0
	b = fV - 4864
	m.G0 = b
	b8 = -1
	g = P
	h = P
	i = P
	k = P
	l = P
	o = P
	p = P
	s = P
	v = P
	aS = P
	bp = P
	bq = P
	br = P
	b9 = P
aR:
	if b8 == 1 {
		d = aS
		e = bp
		c = bq
		f = br
		cz = b9
		goto X
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = w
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = br
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[51]))))
	bs = ca * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	fW = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[53])))
	if uint32(fW) <= uint32(a8) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52]))) = a8 + cb
	fX = *(*int32)(unsafe.Add(a, _consts[54]))
	fY = 37
	*(*uint8)(unsafe.Add(a, uint32(fX+int32(uint32(a8)>>4)))) = uint8(fY)
	x = a8
aT:
	f0 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(f0+x))) = l1
	a9 = x + 32
	cc = 0
aU:
	cd = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[55]))
	ce = f1 + a9
	*(*uint8)(unsafe.Add(a, uint32(ce+-16))) = uint8(cd)
	do = 0
	*(*int64)(unsafe.Add(a, uint32(ce+-24))) = do
	f2 = *(*int32)(unsafe.Add(a, _consts[55]))
	cf = f2 + a9
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(cf+-8))) = do
	cg = cc + 2
	if 2 != cg {
		a9 = a9 + 32
		cc = cg
		goto aU
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(f3+x)+4)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[55]))
	E = Q + x
	q3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = q3
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+32)) = uint8(dp)
	if uint32(base.I32_wrap_i64(dp)) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	f4 = 0
	ch = *(*int32)(unsafe.Add(a, _consts[56]))
	if ch == f4 {
		goto p
	}
	if uint32(x) < uint32(ch) {
		goto aV
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[57]))
	ci = int32(uint32(x) >> 5)
	cj = f5 + ci&134217472 + ci&224
	jO = *(*int64)(unsafe.Add(a, uint32(cj)))
	jP = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	if jO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(jP^-1) == 0 {
		goto p
	}
aV:
	f6 = *(*int32)(unsafe.Add(a, _consts[58]))
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(x)>>9)))) = uint8(f7)
p:
	q4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = q4
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(dq)
	if uint32(base.I32_wrap_i64(dq)) < 3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	f8 = 0
	ck = *(*int32)(unsafe.Add(a, _consts[56]))
	if ck == f8 {
		goto q
	}
	if uint32(x) < uint32(ck) {
		goto aW
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[57]))
	cl = int32(uint32(x) >> 5)
	cm = f9 + cl&134217472 + cl&224
	jQ = *(*int64)(unsafe.Add(a, uint32(cm)))
	jR = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	if jQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(jR^-1) == 0 {
		goto q
	}
aW:
	ga = *(*int32)(unsafe.Add(a, _consts[58]))
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ga+int32(uint32(x)>>9)))) = uint8(gb)
q:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(dr+-1) {
		goto aX
	}
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	fe = float64(0)
	if base.F64_gt(fd, fe)|base.F64_lt(fd, fe) == 1 {
		goto Y
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
Z:
	m.G0 = b + 4864
	return
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q2
	goto Z
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 0
	goto ab
aY:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q0
	goto ab
a:
	jy = int32(m.ExcTag)
	qY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jy == 0 {
		goto aZ
	}
	m.ExcPending = 1
a0:
	return
X:
	if cz != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	gv = *(*int32)(unsafe.Add(a, _consts[59]))
	gw = Fn2579(m, gv+157, f)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	fk = base.F64_convert_i32_u(gw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fk
	gy = 2
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[51]))))
	bx = cA * 12
	ba = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[52])))
	gz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[53])))
	if uint32(gz) <= uint32(ba) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[52]))) = ba + cB
	gA = *(*int32)(unsafe.Add(a, _consts[54]))
	gB = 7
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(ba)>>4)))) = uint8(gB)
	bb = ba
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(bb)
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[55]))
	bc = gE + bb
	*(*uint16)(unsafe.Add(a, uint32(bc)+2)) = uint16(gy)
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(gD)
	*(*int64)(unsafe.Add(a, uint32(bc)+4)) = 65536
	cC = bb + 16
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto a4
	}
	cE = cD
a5:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cE
	q5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	bd = c + base.I32_trunc_sat_f64_u(q5)
	gF = 6
	*(*uint8)(unsafe.Add(a, uint32(bd)+16)) = uint8(gF)
	*(*float64)(unsafe.Add(a, uint32(bd)+24)) = fk
	gG = 1
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(gG)
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if cF != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	gH = Fn2581(m, 91176)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.F64_convert_i32_u(gH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dy
	Fn1456(m, b+4320, b+2584, 1059416, b+2568)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
a7:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dA
	Fn2612(m, b+4696, b+2552, 91144, 1059488)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d)))
	if gL != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	Fn2501(m, 42, 67560)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto aa
aS:
	fZ = Fn2503(m, cb, 37)
	a = m.M
	x = fZ
	goto aT
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	ff = base.F64_convert_i32_u(bt)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ff
	cn = Q + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+528)))
	b4 = *(*float64)(unsafe.Add(a, uint32(cn)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.I64_extend_i32_u(bu) & 255
	au = b + 4704
	if 1 < uint32((bu+-1)&255) {
		goto a9
	}
	fg = float64(0)
	if base.F64_gt(b4, fg)|base.F64_lt(b4, fg) == 1 {
		goto i
	}
ba:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	fh = base.F64_convert_i32_u(co)
	cp = co
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fh
	cq = Q + cp
	ge = 2
	*(*uint8)(unsafe.Add(a, uint32(cq)+528)) = uint8(ge)
	*(*int64)(unsafe.Add(a, uint32(cq)+520)) = 4607182418800017408
	gf = *(*int32)(unsafe.Add(a, _consts[65]))
	if gf != 0 {
		fi = float64(57576)
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	gg = Fn1311(m)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	fi = base.F64_convert_i32_u(gg)
bc:
	ds = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fi
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = dt
	du = 4680990985105178624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ds
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dt
	Fn1139(m, b+4680, b+2664, b+2648, 597382131)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, _consts[65]))
	if gj != 0 {
		fj = float64(57576)
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	gk = Fn1311(m)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	fj = base.F64_convert_i32_u(gk)
bd:
	dv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fj
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dw
	dx = 4680990985105178624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dx
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dv
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bk
	Fn1142(m, b+4352, b+2632, b+2616, b+2600, 597382131)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = 0
	cr = *(*int32)(unsafe.Add(a, _consts[72]))
	cs = cr + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gn
	gp = *(*int32)(unsafe.Add(a, _consts[73]))
	if cr < gp {
		cw = cs
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	gq = 0
	ct = *(*int32)(unsafe.Add(a, _consts[72]))
	bv = *(*int32)(unsafe.Add(a, _consts[73]))
	if ct <= bv {
		cu = bv
		goto be
	}
	bw = bv
bf:
	if bw != 0 {
		goto bg
	}
	a3 = 8
bh:
	if a3 < ct {
		bw = a3
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = a3
	cu = a3
be:
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[74]))
	cv = Fn906(m, gs, cu*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[74])) = cv
	if cv != 0 {
		goto bi
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if dr == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jT
	gc = Fn2487(m, b+2696)
	a = m.M
	if gc == 0 {
		goto i
	}
	goto Y
a9:
	if bu&255 == 0 {
		fh = ff
		cp = bt
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jV
	gd = Fn2487(m, b+2680)
	a = m.M
	if gd != 0 {
		goto i
	}
	goto ba
ac:
	gu = *(*int32)(unsafe.Add(a, _consts[74]))
	cx = gu + cw*164 + -164
	cy = b + 2716
	if cy == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	d = au
	e = E
	c = Q
	f = x
	cz = 0
	goto X
bi:
	gt = *(*int32)(unsafe.Add(a, _consts[72]))
	cw = gt
	goto ac
bg:
	a3 = bw << 1
	goto bh
bj:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = 37
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(di)
	dj = c + di
	jj = 2
	*(*uint8)(unsafe.Add(a, uint32(dj)+528)) = uint8(jj)
	*(*int64)(unsafe.Add(a, uint32(dj)+520)) = 0
	jk = *(*int32)(unsafe.Add(a, _consts[65]))
	if jk != 0 {
		fO = float64(57576)
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	jl = Fn1311(m)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	fO = base.F64_convert_i32_u(jl)
bk:
	e6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = fO
	e7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e7
	e8 = 4680990985105178624
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e6
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e7
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qE
	Fn1142(m, b+2768, b+152, b+136, b+120, 597382131)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if jo != 1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qG
	Fn2499(m, b+8)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto aa
b:
	jh = 0
	ji = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = ji + -1
	ab = g
	ac = G
	ad = H
	ae = I
	af = J
	ag = K
	ah = L
	ai = N
	aj = O
	goto s
j:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	ax = base.I32_wrap_i64(d9)
	bA = ax & -129
	q9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	cO = base.I32_trunc_sat_f64_u(q9)
	V = c + cO
	b5 = base.F64_convert_i32_u(cO)
	Y = s
bm:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = li
	hw = base.B2i32(ax != 72)
	if ax != 72 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	hx = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(hx)
bo:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if ln != 1 {
		goto ad
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if lo != 1 {
		goto ad
	}
	ra = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	rb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_lt(ra, rb) != 0 {
		goto ae
	}
	n = Y
t:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l4
	hL = base.B2i32(bl&4294967295 != 72)
	if bl&4294967295 != 72 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	hM = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(hM)
bq:
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if eh != 1 {
		goto br
	}
	if eg != 1 {
		goto d
	}
	if base.F64_ne(fz, fA) != 0 {
		goto d
	}
e:
	if bl&4294967295 != 72 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	hS = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(hS)
	bC = b + 4592
af:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	rd = *(*float64)(unsafe.Add(a, uint32(bC)))
	W = base.F64_add(rd, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = W
	if d9&4294967295 != 72 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 1
	hV = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(hV)
	bD = b + 4576
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	re = *(*float64)(unsafe.Add(a, uint32(bD)))
	b6 = base.F64_add(re, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b6
	if base.F64_ge(W, float64(1)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	if base.F64_ge(b6, float64(0)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	R = o
	az = p
	aQ = b6
bu:
	if av != 72 {
		goto bv
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto bw
	}
	aV = az
	aA = base.I32_trunc_sat_f64_u(W)
bx:
	if 2147483646 < uint32(aA) {
		goto ah
	}
	if base.F64_ne(W, base.F64_convert_i32_u(aA)) != 0 {
		goto ah
	}
	hY = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(hY) <= uint32(aA) {
		goto u
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(hZ) <= uint32(aA) {
		goto u
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(c+h0+aA<<3)))
	if aJ == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(aJ) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aJ
v:
	en = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = en
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mP
	if base.I32_wrap_i64(en) != 0 {
		goto bz
	}
	eo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eo
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eo
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = mQ
	Fn1583(m, b+3664, b+1432, aA)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mS
bz:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mU
	F = aV
w:
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mW
	if ax != 72 {
		goto bA
	}
	if base.F64_gt(aQ, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	aq = R
	aB = base.I32_trunc_sat_f64_u(aQ)
bB:
	if 2147483646 < uint32(aB) {
		goto aj
	}
	if base.F64_ne(aQ, base.F64_convert_i32_u(aB)) != 0 {
		goto aj
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(h5) <= uint32(aB) {
		goto k
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(h6) <= uint32(aB) {
		goto k
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(c+h7+aB<<3)))
	if aK == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(aK) {
		goto bC
	}
	Z = aq
	as = 1
	at = base.F64_reinterpret_i64(aK)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = at
	fE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if eq != 1 {
		goto bD
	}
	if as != 1 {
		goto g
	}
	if base.F64_ne(fE, at) != 0 {
		goto g
	}
	q = Z
	r = F
	ak = W
c:
	B = k
	S = l
	a2 = ak
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 4607182418800017408
	er = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = er
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if nj != er {
		goto bF
	}
	rk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_ge(rk, float64(1)) != 0 {
		goto ak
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
a1:
	hu = 0
	hv = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = hv + -1
	d7 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	ab = g
	ac = h
	ad = i
	ae = k
	af = l
	ag = o
	ah = p
	ai = s
	aj = v
	goto s
a2:
	gC = Fn2503(m, cB, 7)
	a = m.M
	bb = gC
	goto a3
a4:
	cE = cC
	goto a5
a6:
	*(*uint16)(unsafe.Add(a, uint32(bd)+6)) = uint16(cF)
	goto a7
a8:
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = dB
	dC = 4680999781198200832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dB
	Fn1531(m, b+4304, b+2536, 91200, b+2520, 1147040, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = j6
	Fn2612(m, b+4272, b+2504, 91144, 1059560)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = dF
	dG = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dF
	Fn1141(m, b+4608, b+2488, b+2472)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = bV
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j7
	if 1 < uint64(bV+-1) {
		goto bG
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto al
	}
x:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bW
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kc
	if 1 < uint64(bW+-1) {
		goto bH
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fo = float64(0)
	if base.F64_gt(fn, fo)|base.F64_lt(fn, fo) == 1 {
		goto am
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kp
	Fn2612(m, b+4160, b+2312, 91144, 1059776)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dN
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kr
	Fn1693(m, b+4560, b+2296, b+2280)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = dO
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dO
	Fn1683(m, b+4544, b+2264, b+2248)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = dQ
	dR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dQ
	Fn1683(m, b+4528, b+2232, b+2216)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if 1 < uint64(dS+-1) {
		goto bI
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	fq = float64(0)
	if base.F64_gt(fp, fq)|base.F64_lt(fp, fq) == 1 {
		goto an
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
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kb
	Fn2612(m, b+4240, b+2440, 6264, 1147112)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dH
	goto x
bG:
	if bV == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = j9
	gQ = Fn2487(m, b+2456)
	a = m.M
	if gQ == 0 {
		goto x
	}
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kg
	Fn2612(m, b+4592, b+2408, 91144, 1059632)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	gU = 2
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[51]))))
	by = cG * 12
	be = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	gV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[53])))
	if uint32(gV) <= uint32(be) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52]))) = be + cH
	gW = *(*int32)(unsafe.Add(a, _consts[54]))
	gX = 7
	*(*uint8)(unsafe.Add(a, uint32(gW+int32(uint32(be)>>4)))) = uint8(gX)
	bf = be
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(bf)
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[55]))
	bg = g0 + bf
	*(*uint16)(unsafe.Add(a, uint32(bg)+2)) = uint16(gU)
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(gZ)
	*(*int64)(unsafe.Add(a, uint32(bg)+4)) = 65536
	cI = bf + 16
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto bL
	}
	cK = cJ
bM:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cK
	q6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	bh = c + base.I32_trunc_sat_f64_u(q6)
	g1 = 195
	*(*uint8)(unsafe.Add(a, uint32(bh)+16)) = uint8(g1)
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = 4680999781198200832
	g2 = 1
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(g2)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if cL != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	g3 = Fn2581(m, 91216)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = base.F64_convert_i32_u(g3)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dJ
	Fn1456(m, b+4208, b+2392, 1059704, b+2376)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
bO:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dK
	dL = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dK
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kn
	Fn1140(m, b+4176, b+2360, b+2344, b+2328)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto y
bH:
	if bW == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ke
	gS = Fn2487(m, b+2424)
	a = m.M
	if gS == 0 {
		goto y
	}
	goto am
bJ:
	gY = Fn2503(m, cH, 7)
	a = m.M
	bf = gY
	goto bK
bL:
	cK = cI
	goto bM
bN:
	*(*uint16)(unsafe.Add(a, uint32(bh)+6)) = uint16(cL)
	goto bO
an:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if 1 < uint64(dT+-1) {
		goto bP
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	fs = float64(0)
	if base.F64_gt(fr, fs)|base.F64_lt(fr, fs) == 1 {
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
bI:
	if dS == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kx
	hb = Fn2487(m, b+2200)
	a = m.M
	if hb == 0 {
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
	goto an
ao:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = dU
	dV = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dU
	Fn1705(m, b+4512, b+2168, b+2152)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = dW
	dX = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dW
	Fn1705(m, b+4496, b+2136, b+2120)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bX
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bX
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	q7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	cM = base.I32_trunc_sat_f64_u(q7)
	am = c + cM
	ft = base.F64_convert_i32_u(cM)
	av = base.I32_wrap_i64(bl)
	hf = base.B2i32(av != 72)
	hg = base.B2i32(av&-129 != 67)
	X = v
	dZ = bX
	U = float64(0)
bQ:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kF
	if av != 72 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	hh = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(hh)
bS:
	if dZ != 1 {
		goto ap
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if kK != 1 {
		goto ap
	}
	q8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_lt(U, q8) == 0 {
		j = X
		goto j
	}
bT:
	if av != 72 {
		goto bU
	}
	if base.F64_gt(U, float64(-1)) == 0 {
		goto aq
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto aq
	}
	aT = X
	aw = base.I32_trunc_sat_f64_u(U)
bV:
	if 2147483646 < uint32(aw) {
		goto ar
	}
	if base.F64_ne(U, base.F64_convert_i32_u(aw)) != 0 {
		goto ar
	}
	hl = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(hl) <= uint32(aw) {
		goto z
	}
	hm = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(hm) <= uint32(aw) {
		goto z
	}
	hn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(c+hn+aw<<3)))
	if aH == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(aH) {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = aH
A:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d1
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k7
	if base.I32_wrap_i64(d1) != 0 {
		goto bX
	}
	d2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d2
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d2
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k8
	Fn1583(m, b+4048, b+1960, aw)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = la
bX:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lc
	ap = aT
B:
	d3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d3
	d4 = 4680999781198200832
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d3
	Fn1706(m, b+3968, b+1944, b+1928)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(d5+-1) {
		goto bY
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		j = ap
		goto j
	}
as:
	d6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d6
	fw = base.F64_add(U, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fw
	X = ap
	dZ = d6
	U = fw
	goto bQ
bP:
	if dT == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kz
	hc = Fn2487(m, b+2184)
	a = m.M
	if hc == 0 {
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
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kH
	Fn1690(m, b+4080, b+2104)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kJ
	goto bS
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kO
	hj = Fn2606(m, b+2088, b+2072)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if hj != -1 {
		j = X
		goto j
	}
	goto bT
z:
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d0
	goto A
bU:
	if av&-129 != 67 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kY
	Fn1086(m, b+4000, b+2024, b+2008)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k0
	ap = X
	goto B
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(U, float64(0)) != 0 {
		goto b0
	}
	bz = 0
b1:
	aT = bz
	aw = bz
	goto bV
b0:
	bz = -1
	goto b1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kS
	Fn1683(m, b+4016, b+1992, b+1976)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kU
	ap = aT
	goto B
bW:
	if aH&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aT
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
		cN = b + 4064
		*(*int64)(unsafe.Add(a, uint32(cN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto A
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = k4
	Fn1683(m, b+3984, b+2056, b+2040)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k6
	ap = X
	goto B
bY:
	if d5 == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lg
	ht = Fn2487(m, b+1912)
	a = m.M
	if ht != 0 {
		j = ap
		goto j
	}
	goto as
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lk
	Fn1690(m, b+3936, b+1896)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lm
	goto bo
ae:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if ax != 72 {
		goto b2
	}
	if bY != 1 {
		goto C
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(a6, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(a6, float64(4.294967296e+09)) == 0 {
		goto at
	}
	aU = Y
	ay = base.I32_trunc_sat_f64_u(a6)
b3:
	if 2147483646 < uint32(ay) {
		goto au
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(ay)) != 0 {
		goto au
	}
	hB = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(hB) <= uint32(ay) {
		goto D
	}
	hC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(hC) <= uint32(ay) {
		goto D
	}
	hD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aI = *(*int64)(unsafe.Add(a, uint32(c+hD+ay<<3)))
	if aI == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(aI) {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = aI
E:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eb
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lL
	if base.I32_wrap_i64(eb) != 0 {
		goto b5
	}
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ec
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ec
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lM
	Fn1583(m, b+3904, b+1752, ay)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lO
b5:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lQ
	an = aU
	bi = 1
F:
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ed
	ee = 4680999781198200832
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ed
	Fn1706(m, b+3824, b+1736, b+1720)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if 1 < uint64(ef+-1) {
		goto b6
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	fy = float64(0)
	if base.F64_gt(fx, fy)|base.F64_lt(fx, fy) == 1 {
		n = an
		goto t
	}
av:
	if bi != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lW
	Fn1001(m, b+3792, b+168)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lY
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	rc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_add(rc, float64(1))
	Y = an
	goto bm
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ls
	hz = Fn2606(m, b+1880, b+1864)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if hz != -1 {
		n = Y
		goto t
	}
	goto ae
D:
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ea
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lI
	Fn1683(m, b+3840, b+1816, b+1800)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lK
	an = Y
	bi = base.B2i32(base.I32_wrap_i64(bY) == 1)
	goto F
b2:
	if bA != 67 {
		goto C
	}
	if bY != 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lC
	Fn1086(m, b+3856, b+1848, b+1832)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lE
	an = Y
	bi = 1
	goto F
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(a6, float64(0)) != 0 {
		goto b8
	}
	bB = 0
b9:
	aU = bB
	ay = bB
	goto b3
b8:
	bB = -1
	goto b9
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lw
	Fn1683(m, b+3872, b+1784, b+1768)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ly
	an = aU
	bi = 1
	goto F
b4:
	if aI&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aU
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
		cP = b + 3920
		*(*int64)(unsafe.Add(a, uint32(cP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	goto E
b6:
	if ef == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lU
	hJ = Fn2487(m, b+1704)
	a = m.M
	if hJ != 0 {
		n = an
		goto t
	}
	goto av
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = l6
	Fn1690(m, b+3776, b+1688)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = l8
	goto bq
d:
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = me
	if ax != 72 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 1
	hP = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(hP)
cb:
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if ej != 1 {
		goto cc
	}
	if ei != 1 {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.F64_eq(fB, fC) != 0 {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
br:
	cQ = base.I32_wrap_i64(eg)
	cR = base.I32_wrap_i64(eh)
	if cR&-129 != 67 {
		goto cd
	}
	if cQ&-129 == 67 {
		goto ce
	}
cd:
	if cR != cQ {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fz) != base.I32_trunc_sat_f64_u(fA) {
		goto d
	}
	goto e
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mc
	hO = Fn2594(m, b+1672, b+1656)
	a = m.M
	if hO != 0 {
		goto e
	}
	goto d
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mg
	Fn1690(m, b+3760, b+1640)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mi
	goto cb
cc:
	cS = base.I32_wrap_i64(ei)
	cT = base.I32_wrap_i64(ej)
	if cT&-129 != 67 {
		goto cf
	}
	if cS&-129 == 67 {
		goto cg
	}
cf:
	if cT != cS {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.I32_trunc_sat_f64_u(fB) == base.I32_trunc_sat_f64_u(fC) {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mm
	hR = Fn2594(m, b+1624, b+1608)
	a = m.M
	if hR == 0 {
		q = o
		r = p
		ak = U
		goto c
	}
	goto e
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mo
	Fn1690(m, b+3744, b+1592)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ek
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mp
	if ek == 1 {
		bC = b + 4592
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mr
	Fn1001(m, b+3728, b+1576)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	bC = b + 3728
	goto af
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mt
	Fn1690(m, b+3712, b+1560)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = el
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mu
	if el == 1 {
		bD = b + 4576
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = mw
	Fn1001(m, b+3696, b+1544)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	bD = b + 3696
	goto ag
ch:
	q = Z
	r = F
	ak = W
	goto c
u:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = em
	goto v
bv:
	if av&-129 != 67 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mG
	Fn1086(m, b+3616, b+1496, b+1480)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mI
	F = az
	goto w
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(W, float64(0)) != 0 {
		goto cj
	}
	bE = 0
ck:
	aV = bE
	aA = bE
	goto bx
cj:
	bE = -1
	goto ck
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = mA
	Fn1683(m, b+3632, b+1464, b+1448)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mC
	F = aV
	goto w
by:
	if aJ&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aV
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
		cU = b + 3680
		*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aJ)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = int64(uint64(aJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
	goto v
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mM
	Fn1683(m, b+3600, b+1528, b+1512)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mO
	F = az
	goto w
bA:
	if bA != 67 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = m8
	Fn1086(m, b+3520, b+1384, b+1368)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	ri = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	Z = R
	as = m9
	at = ri
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(aQ, float64(0)) != 0 {
		goto cm
	}
	bF = 0
cn:
	aq = bF
	aB = bF
	goto bB
cm:
	bF = -1
	goto cn
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = m3
	Fn1683(m, b+3536, b+1352, b+1336)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	rh = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	Z = aq
	as = m4
	at = rh
	goto f
k:
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ep
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ep
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = mY
	Fn1583(m, b+3568, b+1320, aB)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	rg = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	Z = aq
	as = mZ
	at = rg
	goto f
bC:
	if aK&4398046511104 == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	cV = b + 3584
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	rf = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	bZ = mX
	fD = rf
cp:
	if base.I32_wrap_i64(bZ) != 0 {
		Z = aq
		as = bZ
		at = fD
		goto f
	}
	goto k
co:
	bZ = int64(uint64(aK)>>43) & 255
	fD = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto cp
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nd
	Fn1683(m, b+3504, b+1416, b+1400)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	rj = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	Z = R
	as = ne
	at = rj
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	b7 = base.F64_add(aQ, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b7
	if base.F64_ge(b7, float64(0)) != 0 {
		R = Z
		az = F
		aQ = b7
		goto bu
	}
	goto ch
bD:
	cW = base.I32_wrap_i64(as)
	cX = base.I32_wrap_i64(eq)
	if cX&-129 != 67 {
		goto cq
	}
	if cW&-129 == 67 {
		goto cr
	}
cq:
	if cX != cW {
		goto g
	}
	if base.I32_trunc_sat_f64_u(fE) != base.I32_trunc_sat_f64_u(at) {
		goto g
	}
	q = Z
	r = F
	ak = W
	goto c
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ni
	ic = Fn2594(m, b+1304, b+1288)
	a = m.M
	if ic != 0 {
		q = Z
		r = F
		ak = W
		goto c
	}
	goto g
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = 0
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = es
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if no != es {
		goto cs
	}
	rl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_ge(rl, float64(0)) != 0 {
		goto aw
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
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = nn
	id = Fn2606(m, b+1272, b+1256)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if 0 < id {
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
	goto ak
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if cY != 72 {
		goto ct
	}
	if base.F64_gt(a2, float64(-1)) == 0 {
		goto ax
	}
	if base.F64_lt(a2, float64(4.294967296e+09)) == 0 {
		goto ax
	}
	aC = base.I32_trunc_sat_f64_u(a2)
	aW = S
cu:
	if 2147483646 < uint32(aC) {
		goto ay
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(aC)) != 0 {
		goto ay
	}
	rm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	cZ = base.I32_trunc_sat_f64_u(rm)
	bH = c + cZ
	ii = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(ii) <= uint32(aC) {
		goto G
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if uint32(ij) <= uint32(aC) {
		goto G
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(c+ik+aC<<3)))
	if aL == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(aL) {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aL
H:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eu
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nL
	if base.I32_wrap_i64(eu) != 0 {
		goto cw
	}
	ev = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(cZ)
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ev
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nM
	Fn1583(m, b+3472, b+1112, aC)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nO
cw:
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nQ
	t = aW
I:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nS
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if ax != 72 {
		goto cx
	}
	if b0 != 1 {
		goto J
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_gt(a7, float64(-1)) == 0 {
		goto az
	}
	if base.F64_lt(a7, float64(4.294967296e+09)) == 0 {
		goto az
	}
	aD = base.I32_trunc_sat_f64_u(a7)
	aX = B
cy:
	if 2147483646 < uint32(aD) {
		goto aA
	}
	if base.F64_ne(a7, base.F64_convert_i32_u(aD)) != 0 {
		goto aA
	}
	ip = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(ip) <= uint32(aD) {
		goto K
	}
	iq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(iq) <= uint32(aD) {
		goto K
	}
	ir = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(c+ir+aD<<3)))
	if aM == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(aM) {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aM
L:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ex
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ob
	if base.I32_wrap_i64(ex) != 0 {
		goto cA
	}
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ey
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ey
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oc
	Fn1583(m, b+3376, b+1000, aD)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = oe
cA:
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = og
	a4 = 1
	u = aX
M:
	fF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	fG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if eA != 1 {
		goto cB
	}
	if ez != 1 {
		goto l
	}
	if base.F64_eq(fF, fG) != 0 {
		goto N
	}
l:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if eB != 1 {
		goto aB
	}
	rn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_ne(rn, float64(1)) != 0 {
		goto aB
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b1
	eC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eC
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = om
	a5 = b + 920
	aY = b + 904
	ix = m.G0
	ar = ix - 32
	m.G0 = ar
	eD = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if eD != b1 {
		goto cC
	}
	on = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	ro = *(*float64)(unsafe.Add(a, uint32(a5)))
	rp = *(*float64)(unsafe.Add(a, uint32(aY)))
	bj = base.B2i32(on == 1) & base.F64_eq(ro, rp)
O:
	m.G0 = ar + 32
	if bj != 0 {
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
aB:
	bJ = a4
	C = h
	aa = i
	bK = base.B2i32(base.I32_wrap_i64(eB) == 1)
aC:
	if bK&1 != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ot
	Fn1001(m, b+3280, b+888)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ov
cD:
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ox
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	rs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	al = base.F64_add(rs, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	if bJ&1 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = oz
	Fn1001(m, b+3264, b+872)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = oB
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	rt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	aR = base.F64_add(rt, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aR
	if base.F64_lt(aR, float64(0)) != 0 {
		z = C
		A = aa
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if c6 != 72 {
		goto cF
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aD
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aD
	}
	aZ = aa
	aE = base.I32_trunc_sat_f64_u(al)
cG:
	if 2147483646 < uint32(aE) {
		goto aE
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aE)) != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ru = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	c7 = base.I32_trunc_sat_f64_u(ru)
	c8 = *(*int32)(unsafe.Add(a, _consts[55]))
	bM = c8 + c7
	iB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(iB) <= uint32(aE) {
		goto cH
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if uint32(aE) < uint32(iC) {
		goto cI
	}
cH:
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eE
m:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if iE != 0 {
		goto cJ
	}
	eG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(c7)
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eG
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = oC
	Fn1583(m, b+3248, b+760, aE)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oE
cJ:
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oG
	y = aZ
P:
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oY
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if c9 != 72 {
		goto cK
	}
	if base.F64_gt(aR, float64(-1)) == 0 {
		goto aF
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) == 0 {
		goto aF
	}
	a0 = C
	aF = base.I32_trunc_sat_f64_u(aR)
cL:
	if 2147483646 < uint32(aF) {
		goto aG
	}
	if base.F64_ne(aR, base.F64_convert_i32_u(aF)) != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	rv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	da = base.I32_trunc_sat_f64_u(rv)
	db = *(*int32)(unsafe.Add(a, _consts[55]))
	bO = db + da
	iJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(iJ) <= uint32(aF) {
		goto cM
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if uint32(aF) < uint32(iK) {
		goto cN
	}
cM:
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eH
n:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if iM != 0 {
		goto cO
	}
	eJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(da)
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = oZ
	Fn1583(m, b+3184, b+648, aF)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o1
cO:
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = o3
	D = a0
Q:
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if eL != 1 {
		goto cP
	}
	if eK != 1 {
		z = D
		A = y
		goto h
	}
	if base.F64_eq(fH, fI) != 0 {
		goto R
	}
	z = D
	A = y
h:
	de = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if de != 72 {
		goto cQ
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aH
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aH
	}
	a1 = g
	aG = base.I32_trunc_sat_f64_u(al)
cR:
	if 2147483646 < uint32(aG) {
		goto aI
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aG)) != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	ao = b + 3120
	rw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	df = base.I32_trunc_sat_f64_u(rw)
	dg = *(*int32)(unsafe.Add(a, _consts[55]))
	bQ = dg + df
	iS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(iS) <= uint32(aG) {
		goto cS
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if uint32(aG) < uint32(iT) {
		goto cT
	}
cS:
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = eM
	*(*int64)(unsafe.Add(a, uint32(ao))) = eM
o:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eO
	po = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = po
	if base.I32_wrap_i64(eO) != 0 {
		goto cU
	}
	eP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(df)
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eP
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = pp
	Fn1583(m, b+3104, b+440, aG)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pr
cU:
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pt
	T = a1
S:
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bm
	eQ = 4681006378267967488
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bm
	eR = 4681007477779595264
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	Fn1694(m, b+3024, b+424, b+408, b+392)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eS
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pO
	bR = base.I32_wrap_i64(eS)
	if bR < 6 {
		goto T
	}
	rx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.B2i32(bR == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rx) == 0) != 0 {
		goto T
	}
	if bR|128 == 195 {
		goto T
	}
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eT
	eU = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eT
	Fn1127(m, b+2976, b+376, b+360)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pS
cV:
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eV
	eW = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eW
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = pW
	Fn1168(m, b+4416, b+344, b+328)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = pY
	Fn2612(m, b+2928, b+312, 91200, 1147184)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bn
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	if 1 < uint64(bn+-1) {
		goto cW
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	fK = float64(0)
	if base.F64_gt(fJ, fK)|base.F64_lt(fJ, fK) == 1 {
		goto aJ
	}
U:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = b2
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p5
	if 1 < uint64(b2+-1) {
		goto cX
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	fM = float64(0)
	if base.F64_gt(fL, fM)|base.F64_lt(fL, fM) == 1 {
		goto aK
	}
V:
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = i9 + -1
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = qf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	ab = T
	ac = z
	ad = A
	ae = u
	af = t
	ag = q
	ah = r
	ai = n
	aj = j
	goto s
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ns
	ig = Fn2606(m, b+1240, b+1224)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if 0 < ig {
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
	goto aw
G:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = et
	goto H
ct:
	if cY&-129 != 67 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nC
	Fn1086(m, b+3424, b+1176, b+1160)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nE
	t = S
	goto I
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(a2, float64(0)) != 0 {
		goto cZ
	}
	bG = 0
c0:
	aC = bG
	aW = bG
	goto cu
cZ:
	bG = -1
	goto c0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nw
	Fn1683(m, b+3440, b+1144, b+1128)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ny
	t = aW
	goto I
cv:
	if aL&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aW
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
		c0 = b + 3488
		*(*int64)(unsafe.Add(a, uint32(c0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto H
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = nI
	Fn1683(m, b+3408, b+1208, b+1192)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nK
	t = S
	goto I
K:
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ew
	goto L
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n8
	Fn1683(m, b+3312, b+1064, b+1048)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oa
	a4 = base.B2i32(base.I32_wrap_i64(b0) == 1)
	u = B
	goto M
cx:
	if bA != 67 {
		goto J
	}
	if b0 != 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = n2
	Fn1086(m, b+3328, b+1096, b+1080)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n4
	a4 = 1
	u = B
	goto M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(a7, float64(0)) != 0 {
		goto c1
	}
	bI = 0
c2:
	aD = bI
	aX = bI
	goto cy
c1:
	bI = -1
	goto c2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nW
	Fn1683(m, b+3344, b+1032, b+1016)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = nY
	a4 = 1
	u = aX
	goto M
cz:
	if aM&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aX
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
		c1 = b + 3392
		*(*int64)(unsafe.Add(a, uint32(c1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto L
N:
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if je == 1 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qr
	Fn1001(m, b+2832, b+952)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qt
c3:
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	rA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fN = base.F64_add(rA, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fN
	if a4 != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qx
	Fn1001(m, b+2816, b+936)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = qz
c4:
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	rB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_add(rB, float64(-1))
	B = u
	S = t
	a2 = fN
	goto bE
cB:
	c2 = base.I32_wrap_i64(ez)
	c3 = base.I32_wrap_i64(eA)
	if c3&-129 != 67 {
		goto c5
	}
	if c2&-129 == 67 {
		goto c6
	}
c5:
	if c3 != c2 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(fF) != base.I32_trunc_sat_f64_u(fG) {
		goto l
	}
	goto N
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ok
	iw = Fn2594(m, b+984, b+968)
	a = m.M
	if iw != 0 {
		goto N
	}
	goto l
cC:
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	c5 = base.I32_wrap_i64(eD)
	if c5&-129 != 67 {
		goto c7
	}
	if c4&-129 == 67 {
		oo = *(*int64)(unsafe.Add(a, uint32(a5)+8))
		*(*int64)(unsafe.Add(a, uint32(ar)+24)) = oo
		op = *(*int64)(unsafe.Add(a, uint32(a5)))
		*(*int64)(unsafe.Add(a, uint32(ar)+16)) = op
		oq = *(*int64)(unsafe.Add(a, uint32(aY)))
		*(*int64)(unsafe.Add(a, uint32(ar))) = oq
		or = *(*int64)(unsafe.Add(a, uint32(aY)+8))
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = or
		iy = Fn2594(m, ar+16, ar)
		a = m.M
		bj = iy
		goto O
	}
c7:
	if c5 != c4 {
		bj = 0
		goto O
	}
	rq = *(*float64)(unsafe.Add(a, uint32(a5)))
	rr = *(*float64)(unsafe.Add(a, uint32(aY)))
	bj = base.B2i32(base.I32_trunc_sat_f64_u(rq) == base.I32_trunc_sat_f64_u(rr))
	goto O
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 4607182418800017408
	e4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = e4
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if qg != e4 {
		goto c8
	}
	ry = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_ge(ry, float64(1)) != 0 {
		goto aL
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
cF:
	if c6&-129 != 67 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oO
	Fn1086(m, b+3216, b+824, b+808)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oQ
	y = aa
	goto P
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto da
	}
	bL = 0
db:
	aZ = bL
	aE = bL
	goto cG
da:
	bL = -1
	goto db
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = oK
	Fn1683(m, b+4480, b+792, b+776)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	y = aZ
	goto P
cI:
	iD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(c8+iD+aE<<3)))
	if aN == 0 {
		eF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eF
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eF
		goto m
	}
	if !(18444492273895866367 < uint64(aN)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
		goto m
	}
	if aN&4398046511104 != 0 {
		Fn2482(m, b+4464, aN)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = int64(uint64(aN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto m
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = oU
	Fn1683(m, b+3200, b+856, b+840)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oW
	y = aa
	goto P
cK:
	if c9&-129 != 67 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pb
	Fn1086(m, b+3152, b+712, b+696)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pd
	D = C
	goto Q
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(aR, float64(0)) != 0 {
		goto dd
	}
	bN = 0
de:
	a0 = bN
	aF = bN
	goto cL
dd:
	bN = -1
	goto de
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o7
	Fn1683(m, b+4448, b+680, b+664)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	D = a0
	goto Q
cN:
	iL = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(db+iL+aF<<3)))
	if aO == 0 {
		eI = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = eI
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eI
		goto n
	}
	if !(18444492273895866367 < uint64(aO)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aO
		goto n
	}
	if aO&4398046511104 != 0 {
		Fn2482(m, b+4432, aO)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto n
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ph
	Fn1683(m, b+3136, b+744, b+728)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pj
	D = C
	goto Q
cP:
	dc = base.I32_wrap_i64(eK)
	dd = base.I32_wrap_i64(eL)
	if dd&-129 != 67 {
		goto df
	}
	if dc&-129 == 67 {
		goto dg
	}
df:
	if dd != dc {
		z = D
		A = y
		goto h
	}
	if base.I32_trunc_sat_f64_u(fH) != base.I32_trunc_sat_f64_u(fI) {
		z = D
		A = y
		goto h
	}
	goto R
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pn
	iR = Fn2594(m, b+632, b+616)
	a = m.M
	if iR != 0 {
		goto R
	}
	z = D
	A = y
	goto h
cQ:
	if de&-129 != 67 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pD
	Fn1086(m, b+3056, b+504, b+488)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pF
	T = g
	goto S
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto di
	}
	bP = 0
dj:
	a1 = bP
	aG = bP
	goto cR
di:
	bP = -1
	goto dj
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = px
	Fn1683(m, b+3072, b+472, b+456)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pz
	T = a1
	goto S
cT:
	iU = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(dg+iU+aG<<3)))
	if aP == 0 {
		eN = 0
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = eN
		*(*int64)(unsafe.Add(a, uint32(ao))) = eN
		goto o
	}
	if !(18444492273895866367 < uint64(aP)) {
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(ao))) = aP
		goto o
	}
	if aP&4398046511104 != 0 {
		Fn2482(m, ao, aP)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto o
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pJ
	Fn1683(m, b+3040, b+536, b+520)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pL
	T = g
	goto S
T:
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pU
	goto cV
aJ:
	eY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eY
	eZ = 4681008027535409152
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	Fn1706(m, b+2912, b+280, b+264)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = p4
	goto U
cW:
	if bn == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p0
	i3 = Fn2487(m, b+296)
	a = m.M
	if i3 == 0 {
		goto U
	}
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	p8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p9
	Fn2612(m, b+2880, b+232, 91200, 1147256)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = e1
	e2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e2
	e3 = 4681008027535409152
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e0
	Fn1694(m, b+2864, b+216, b+200, b+184)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qd
	goto V
cX:
	if b2 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p7
	i5 = Fn2487(m, b+248)
	a = m.M
	if i5 == 0 {
		goto V
	}
	goto aK
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 0
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e5
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if ql != e5 {
		goto dk
	}
	dh = 1
	rz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_ge(rz, float64(0)) != 0 {
		bJ = dh
		C = D
		aa = y
		bK = dh
		goto aC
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
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qk
	ja = Fn2606(m, b+600, b+584)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if 0 < ja {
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
	goto aL
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = qp
	jc = Fn2606(m, b+568, b+552)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	bS = 1
	if jc < bS {
		bJ = bS
		C = D
		aa = y
		bK = bS
		goto aC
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
bl:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if jq == 2 {
		qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qH
		qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		*(*int64)(unsafe.Add(a, uint32(l0))) = qI
		goto Z
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e9+-1) {
		goto dl
	}
	fP = *(*float64)(unsafe.Add(a, uint32(l2)))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto aM
	}
aN:
	*(*int64)(unsafe.Add(a, uint32(d))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 0
dm:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b3
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qT
	if 1 < uint64(b3+-1) {
		goto dn
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fU = float64(0)
	if base.F64_gt(fT, fU)|base.F64_lt(fT, fU) == 1 {
		goto aO
	}
	goto r
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qM
	Fn2612(m, b+2752, b+88, 91200, 1147328)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bo
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bo
	if 1 < uint64(bo+-1) {
		goto do
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) != 1 {
		goto W
	}
aP:
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qS
	goto dm
dl:
	if e9 == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qK
	jr = Fn2487(m, b+104)
	a = m.M
	if jr == 0 {
		goto aN
	}
	goto aM
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qQ
	Fn2612(m, b+2736, b+56, 320, 1147400)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fb
	goto aP
do:
	if bo == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qO
	jt = Fn2487(m, b+72)
	a = m.M
	if jt != 0 {
		goto aP
	}
	goto W
aO:
	jw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = qX
	Fn219(m, b+2720, jw, b+24)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto aY
dn:
	if b3 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qV
	jv = Fn2487(m, b+40)
	a = m.M
	if jv == 0 {
		goto r
	}
	goto aO
aZ:
	dk = int32(qY)
	m.G0 = b
	dl = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = b + 2716
	dn = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if dn == 0 {
		goto aQ
	}
	if dm == 0 {
		goto aQ
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if jz == dm {
		goto dp
	}
	bU = 0
dq:
	if bU != 0 {
		jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		jB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		jC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		jD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
		jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
		jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
		jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		jL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		jM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		b8 = bU
		g = jM
		h = jL
		i = jK
		k = jJ
		l = jI
		o = jH
		p = jG
		s = jF
		v = jE
		aS = jD
		bp = jC
		bq = jB
		br = jA
		b9 = dl
		goto aR
	}
	Fn20(m, bT, dl)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	bU = dn
	goto dq
}
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, dG, dH, lF, lG, dI, dJ, lH, lI, dK, dL, lJ, lK, dM, dN, lL int64
	var lM, dO, dP, lN, lO, dQ, dR, lP, lQ, dS, dT, lR, lS, dU, dV, lT int64
	var lU, dW, dX, lV, lW, dY, dZ, lX, lY, d0, d1, lZ, l5, d2, d3, l6 int64
	var l7, d4, d5, l8, l9, d6, d7, ma, mb, d8, d9, mc, md, ea, eb, me int64
	var mf, ec, ed, mg, mh, ee, ef, mi, mj, eg, eh, mk, ml, ei, ej, mm int64
	var mn, ek, el, mo, mp, em, en, mq, mr, a0, ax, ms, eo, ep, mt, mu int64
	var mv, mw, mx, my, f, ay, eq, er, mz, mA, mB, mC, mD, mE, es, mF int64
	var mG, mH, mI, mJ, mK, cc, cd, mL, mM, mN, mO, ce, mP, mQ, mR, mS int64
	var mT, a5, et, mU, mV, mW, mX, mY, mZ, az, m0, m1, m2, m3, m4, m5 int64
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, eu, ev, nj int64
	var ew, nk, nl, nm, nn, no, np, nq, ex, ey, nr, ns, ez, nt, nu, eA int64
	var nv, nw, eB, nx, ny, eC, nz, nA, eD, nB, nC, eE, nD, nE, eF, nF int64
	var nG, eG, nH, nI, eH, eI, nJ, nK, eJ, eK, eL, nL, nM, ac, eM, eN int64
	var eO, nN, eP, eQ, D, nO, nP, eR, nQ, nR, eS, nS, nT, eT, nU, nV int64
	var eU, O, eV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8 int64
	var n9, g, eW, eX, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol int64
	var om, on, eY, eZ, oo, op, e0, e1, oq, or, e2, e3, os, ot, e4, e5 int64
	var ou, ov, e6, e7, ow, ox, e8, e9, oy, oz, oA, fa, fb, oB, oC, oD int64
	var oE, oF, oG, oH, oI, oJ, aA, oK, oL, oM, oN, oO, oP, oQ, oR, oS int64
	var oT, oU, oV, oW, oX, oY, oZ, o0, o1, fc, fd, o2, fe, o3, o4, o5 int64
	var o6, o7, o8, o9, pa, pb, pc, pd, ff, fg, pe, pf, fh, fi, pg, ph int64
	var fj, fk, pi, pj, fl, fm, pk, pl, fn, fo, pm, pn, fp, fq, po, pp int64
	var fr, fs, pq, pr, ft, ps, fu, pt, pu, pv, pw, px, py, r, aB, fv int64
	var fw, pz, pA, pB, pC, pD, pE, fx, pF, pG, pH, pI, pJ, pK, cf, cg int64
	var pL, pM, pN, pO, ch, pP, pQ, pR, pS, pT, a6, fy, pU, pV, pW, pX int64
	var pY, pZ, aC, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int64
	var qd, qe, qf, qg, qh, qi, fz, fA, qj, fB, qk, ql, qm, qn, qo, qp int64
	var qq, a7, qr, qs, qt, qu, ci, qv, qw, qx, qy, qz, qA, fC, aD, fD int64
	var fE, qB, qC, qD, qE, qF, fF, qG, cj, qH, qI, qJ, qK, qL, qM, qN int64
	var P, fG, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, E, fH int64
	var fI, q0, q1, fJ, fK, q2, q3, ck, bx, fL, q4, fM, q5, q6, q7, q8 int64
	var q9, ra, i, aE, fN, fO, rb, rc, rd, re, rf, rg, fP, rh, ri, rj int64
	var rk, rl, rm, cl, cm, rn, ro, rp, rq, cn, rr, rs, rt, ru, rv, a8 int64
	var fQ, rw, rx, ry, rz, rA, rB, aF, rC, rD, rE, rF, rG, rH, rI, rJ int64
	var rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, fR, fS, rV, fT, rW int64
	var rX, rY, rZ, r0, r1, r2, a9, r3, fU, r4, r5, fV, r6, r7, fW, r8 int64
	var r9, fX, sa, sb, fY, sc, sd, fZ, se, sf, f0, sg, sh, f1, f2, f3 int64
	var ad, f4, f5, f6, si, f7, f8, F, sj, sk, Q, f9, sl, sm, sn, so int64
	var sp, sq, sr, ss, st, su, sv, sw, j, sx, sy, sz, sA, sB, sC, sD int64
	var sE, ga, gb, sF, sG, gc, gd, sH, sI, co, by, ge, sJ, gf, sK, sL int64
	var sM, sN, sO, sP, l, aG, gg, gh, sQ, sR, sS, sT, sU, sV, gi, sW int64
	var sX, sY, sZ, s0, s1, s2, s3, cp, cq, s4, s5, s6, s7, cr, s8, s9 int64
	var ta, tb, tc, ba, gj, td, te, tf, tg, th, ti, aH, tj, tk, tl, tm int64
	var tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, gk int64
	var gl, tC, gm, tD, tE, tF, tG, tH, tI, tJ, cs, tK, tL, tM, tN, tO int64
	var tP, tQ, tR, tS, R, gn, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2 int64
	var t3, t4, t5, t6, t7, t8, s, t9, ua, ub, uc, ud, ue, gp, uf, ug int64
	var uh, ui, uj, uk, gq, gr, ul, um, bz, gs, un, uo, up, uq, ur, gt int64
	var us, ut, gu, uu, uv, bA, gv, uw, ux, uy, uz, uA, uB, uC, gw, gx int64
	var uD, uE, gy, gz, uF, uG, gA, gB, gC, uH, gD, uI, uJ, uK, uL, n int64
	var aI, gE, gF, uM, uN, uO, uP, uQ, uR, gG, uS, uT, uU, uV, uW, uX int64
	var uY, uZ, gH, gI, u0, u1, u2, u3, gJ, u4, u5, u6, u7, bb, gK, u8 int64
	var u9, va, vb, gL, aJ, gM, gN, vc, vd, ve, vf, vg, vh, vi, vj, vk int64
	var vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA int64
	var vB, ct, vC, gO, vD, vE, gP, gQ, vF, vG, gR, gS, vH, vI, gT, gU int64
	var vJ, vK, gV, S, gW, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV int64
	var vW, o, cu, gX, vX, vY, vZ, v0, v1, v2, v3, v4, gY, T, gZ, g0 int64
	var g1, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, g2, g3, wf, wg, wh int64
	var wi, wj, wk, wl, wm, wn, wo, U, g4, g5, g6, wp, wq, wr, ws, wt int64
	var wu, wv, ww, wx, wy, g7, g8, wz, wA, ae, g9, ha, hb, wB, hc, hd int64
	var G, wC, wD, he, hf, wE, wF, hg, hh, wG, wH, hi, hj, wI, wJ, hk int64
	var wK, hl, wL, wM, wN, wO, wP, wQ, H, aK, hm, hn, wR, wS, wT, wU int64
	var wV, wW, ho, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, cv int64
	var w9, xa, xb, xc, xd, bc, hp, xe, xf, xg, xh, xi, xj, aL, xk, xl int64
	var xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB int64
	var xC, hq, hr, xD, hs, xE, xF, xG, xH, xI, xJ, xK, cw, xL, xM, xN int64
	var xO, xP, V, ht, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1 int64
	var L, hu, hv, x2, x3, af, hw, hx, hy, x4, hz, hA, I, x5, x6, hB int64
	var hC, x7, x8, hD, hE, x9, ya, yb, yc, hF, yd, ye, hG, yf, hH, yg int64
	var yh, yi, yj, yk, yl, aM, hI, hJ, ym, yn, yo, yp, yq, yr, hK, ys int64
	var yt, cx, yu, yv, hL, hM, yw, yx, yy, yz, bB, hN, yA, yB, yC, yD int64
	var bd, hO, yE, yF, yG, yH, yI, aN, yJ, yK, yL, yM, yN, yO, yP, yQ int64
	var yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, hP, hQ, y1, hR, y2, y3 int64
	var y4, y5, y6, y7, y8, hS, y9, za, zb, zc, zd, bC, ze, zf, zg, zh int64
	var zi, zj, zk, zl, zm, zn, zo, zp, hT, zq, hU, zr, zs, zt, zu, zv int64
	var zw, J, aO, hV, hW, zx, zy, zz, zA, zB, zC, hX, zD, zE, zF, zG int64
	var zH, zI, hY, hZ, zJ, zK, zL, zM, bD, h0, zN, zO, zP, zQ, be, h1 int64
	var zR, zS, zT, zU, zV, zW, aP, zX, zY, zZ, z0, z1, z2, z3, z4, z5 int64
	var z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, h2, h3, Ag, h4, Ah, Ai int64
	var Aj, Ak, Al, Am, An, cy, Ao, Ap, Aq, W, h5, Ar, As, At, Au, Av int64
	var Aw, Ax, Ay, Az, AA, AB, AC, N, h6 int64
	var AD, b, Y, c, h, AE, AF, AG, h7, AH, AI, AJ, AK, AL, AM, h8 int32
	var AN, AO, AP, AQ, AR, AS, AT, h9, ia, AU, AV, ib, AW, AX, AY, AZ int32
	var A0, ic, A1, A2, A3, A4, A5, A6, id, A7, A8, A9, ie, Ba, Bb, Bc int32
	var ig, Bd, Be, Bf, Bg, ih, bf, ii, bE, Bh, Bi, Bj, Bk, Bl, Bm, bF int32
	var Bn, ij, Bo, Bp, Bq, Br, Bs, Bt, ik, il, cz, bG, cA, Bu, cB, im int32
	var Bv, Bw, ag, ah, cC, Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG, BH int32
	var BI, cD, BJ, BK, BL, BM, BN, BO, t, in, io, BP, cE, BQ, ip, iq int32
	var ir, aQ, is, cF, BR, BS, BT, BU, BV, BW, BX, ai, k, BY, BZ, B0 int32
	var it, B1, B2, iu, B3, B4, B5, iv, B6, B7, B8, iw, B9, Ca, Cb, ix int32
	var Cc, Cd, Ce, iy, Cf, Cg, Ch, iz, Ci, iA, iB, iC, cG, bH, Cj, Ck int32
	var Cl, a1, bI, iD, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, Cv, iE, Cw int32
	var Cx, Cy, Cz, CA, CB, CC, bJ, CD, CE, CF, CG, cH, iF, aR, iG, cI int32
	var CH, CI, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS, CT, CU, CV, iH int32
	var bg, iI, bK, CW, CX, CY, CZ, C0, C1, bL, C2, iJ, C3, C4, C5, C6 int32
	var C7, C8, iK, iL, cJ, bM, cK, C9, cL, iM, Da, Db, aj, ak, cM, Dc int32
	var Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, cN, Do, Dp, Dq, Dr int32
	var Ds, Dt, u, iN, iO, Du, cO, Dv, iP, iQ, iR, aS, iS, cP, Dw, Dx int32
	var Dy, Dz, DA, DB, DC, DD, DE, iT, DF, DG, e, iU, cQ, DH, DI, DJ int32
	var iV, DK, iW, DL, DM, DN, DO, DP, DQ, iX, DR, DS, DT, iY, bh, iZ int32
	var bN, DU, DV, DW, DX, DY, DZ, bO, D0, i0, D1, D2, D3, D4, D5, D6 int32
	var i1, i2, cR, bP, cS, D7, cT, i3, D8, D9, al, am, cU, Ea, Eb, Ec int32
	var Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, cV, Em, En, Eo, Ep, Eq, Er int32
	var v, i4, i5, Es, cW, Et, i6, i7, i8, aT, i9, cX, Eu, Ev, Ew, Ex int32
	var Ey, Ez, EA, ja, EB, bi, Z, EC, ED, EE, jb, EF, EG, EH, jc, EI int32
	var EJ, EK, jd, EL, EM, EN, je, EO, jf, jg, jh, cY, bQ, EP, EQ, ER int32
	var bj, bR, ji, ES, ET, EU, EV, EW, EX, EY, jj, EZ, E0, E1, jk, bk int32
	var jl, bS, E2, E3, E4, E5, E6, E7, bT, E8, jm, E9, Fa, Fb, Fc, Fd int32
	var Fe, jn, jo, cZ, bU, c0, Ff, c1, jp, Fg, Fh, an, ao, c2, Fi, Fj int32
	var Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, c3, Fu, Fv, Fw, Fx, Fy int32
	var Fz, w, jq, jr, FA, c4, FB, js, jt, ju, aU, jv, c5, FC, FD, FE int32
	var FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, jw, FP, c6, FQ, FR, FS int32
	var c7, FT, jx, FU, c8, FV, FW, FX, FY, jy, bl, jz, bV, FZ, F0, F1 int32
	var F2, F3, F4, bW, F5, jA, F6, F7, F8, F9, Ga, Gb, jB, jC, c9, bX int32
	var da, Gc, db, jD, Gd, Ge, ap, aq, dc, Gf, Gg, Gh, Gi, Gj, Gk, Gl int32
	var Gm, Gn, Go, Gp, Gq, dd, Gr, Gs, Gt, Gu, Gv, Gw, x, jE, jF, Gx int32
	var de, Gy, jG, jH, jI, aV, jJ, jK, df, Gz, GA, GB, GC, GD, GE, GF int32
	var GG, bm, aa, GH, GI, GJ, jL, GK, GL, GM, jM, GN, GO, GP, jN, GQ int32
	var GR, GS, jO, GT, GU, GV, GW, jP, GX, GY, GZ, G1, G2, G3, G4, G5 int32
	var G6, G7, G8, jQ, jR, jS, dg, bY, G9, Ha, Hb, a2, bZ, jT, Hc, Hd int32
	var He, Hf, Hg, Hh, Hi, Hj, jU, bn, jV, b0, Hk, Hl, Hm, Hn, Ho, Hp int32
	var b1, Hq, jW, Hr, Hs, Ht, Hu, Hv, Hw, jX, jY, dh, b2, di, Hx, dj int32
	var jZ, Hy, Hz, ar, as, dk, HA, HB, HC, HD, HE, HF, HG, HH, HI, HJ int32
	var HK, HL, dl, HM, HN, HO, HP, HQ, HR, y, j0, j1, HS, dm, HT, j2 int32
	var j3, j4, aW, j5, dn, HU, HV, HW, HX, HY, HZ, H0, H1, H2, H3, H4 int32
	var H5, j6, j7, j8, j9, do, b3, H6, H7, H8, a3, b4, ka, H9, Ia, Ib int32
	var Ic, Id, Ie, If, Ig, kb, Ih, Ii, kc, Ij, ab, kd, bo, ke, b5, Ik int32
	var Il, Im, In, Io, Ip, b6, Iq, kf, Ir, Is, It, Iu, Iv, Iw, kg, kh int32
	var dp, b7, dq, Ix, dr, ki, at, au, ds, Iy, Iz, IA, IB, IC, ID, IE int32
	var IF, IG, IH, II, IJ, dt, IK, IL, IM, IN, IO, z, kj, kk, IP, du int32
	var IQ, kl, km, kn, aX, ko, dv, IR, IS, IT, IU, IV, IW, IX, kp, IY int32
	var kq, K, X, kr, bp, ks, b8, IZ, I0, I1, I2, I3, I4, b9, I5, I6 int32
	var I7, I8, I9, Ja, Jb, kt, dw, ca, dx, Jc, ku, dy, Jd, Je, av, aw int32
	var dz, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, dA, Jr, Js int32
	var Jt, Ju, Jv, Jw, A, kv, kw, Jx, dB, Jy, kx, ky, kz, aY, kA, dC int32
	var Jz, JA, JB, JC, JD, JE, JF, kB, JG, JH, JI, kC int32
	var JJ, JK, JL, kD, kE, kF, kG, JM, JN, JO, kH, JP, bq, JQ, JR, JS float64
	var dD, aZ, kI, JT, kJ, JU, kK, JV, JW, kL, kM, kN, kO, JX, JY, JZ float64
	var kP, J0, br, J1, J2, kQ, kR, J3, J4, kS, kT, kU, J5, J6, kV, kW float64
	var kX, kY, J7, J8, J9, kZ, Ka, bs, Kb, Kc, Kd, Ke, Kf, k0, k1, k2 float64
	var k3, Kg, Kh, Ki, k4, Kj, bt, Kk, Kl, k5, k6, Km, k7, k8, Kn, k9 float64
	var la, Ko, Kp, lb, lc, B, C, ld, le, lf, lg, Kq, Kr, Ks, lh, Kt float64
	var bu, Ku, Kv, Kw, p, q, cb, li, lj, lk, ll, Kx, Ky, lm, ln, lo float64
	var lp, Kz, KA, KB, lq, KC, bv, KD, KE, dE, lr, KF, KG, ls, lt, a4 float64
	var lu, lv, KH, KI, lw, KJ, KK, KL, lx, dF, KM, ly, lz, lA, lB, lC float64
	var lD, KN, KO, KP, lE, KQ, bw, KR, KS float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bj, Bq, CY, C5, DW, D3, EB, E4, Fb, F1, F8, Hm, Ht, Im, It, I1
	_ = I8
	d = 0
	AD = m.G0
	b = AD - 9920
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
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
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	JJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = c + base.I32_trunc_sat_f64_u(JJ)
	AE = *(*int32)(unsafe.Add(a, uint32(h)))
	switch AE + -1 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
		goto bz
	case 5:
		goto bA
	case 6:
		goto bB
	case 7:
		goto bC
	default:
	}
b:
	yb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = yc
	Fn735(m, b+7360, b+832)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	if 1 < uint64(hF+-1) {
		goto bD
	}
	dE = float64(0)
	kb = *(*int32)(unsafe.Add(a, _consts[55]))
	lr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	if base.F64_gt(lr, dE)|base.F64_lt(lr, dE) != 1 {
		X = kb
		dF = dE
		goto X
	}
	ab = kb
bE:
	hG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = hG
	yf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = yf
	kd = 0
	hH = hG & 4294967295
	if hH != 7 {
		b6 = kd
		goto Y
	}
	KF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bo = base.I32_trunc_sat_f64_u(KF)
	ke = ab + bo
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(ke)+6)))
	if b5 == 0 {
		b6 = bo
		goto Y
	}
	yg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = yh
	Ik = Fn1158(m, b+800)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	if Ik != 0 {
		b6 = bo
		goto Y
	}
	Im = 0
	In = *(*int32)(unsafe.Add(a, _consts[55]))
	Io = *(*int32)(unsafe.Add(a, _consts[148]))
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(In+Io+b5*24)+22)))
	if Ip == 0 {
		goto bF
	}
	b6 = bo
Y:
	yi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = yj
	Fn1005(m, b+9120, b+784)
	a = m.M
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = yl
	KG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	kf = base.I32_trunc_sat_f64_u(KG)
	Ir = *(*int32)(unsafe.Add(a, uint32(ab+kf)))
	kg = kd
	kh = kf
	dp = b6
	b7 = 65536
	dq = Ir
bG:
	Ix = *(*int32)(unsafe.Add(a, _consts[151]))
	if dq == 0 {
		goto c
	}
	dr = ab + kh
	ki = ab + dp
	at = kg + ab + 9
	au = 0
	ds = ab
bH:
	if b7 != 65536 {
		goto bI
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(dr)))
	if uint32(Iy) <= uint32(au) {
		goto Z
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if uint32(Iz) <= uint32(au) {
		goto Z
	}
	IA = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(ds+IA)))
	if aM == 0 {
		goto Z
	}
	if 18444492273895866367 < uint64(aM) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aM
aa:
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = yn
bK:
	ID = int32(*(*uint16)(unsafe.Add(a, uint32(ki)+6)))
	if b7 == ID {
		goto y
	}
	if hH != 7 {
		goto bL
	}
	IE = *(*int32)(unsafe.Add(a, _consts[151]))
	if IE == Ix {
		goto y
	}
bL:
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = yr
	Fn1523(m, b+7344, b+768, b+752)
	a = m.M
	IF = m.ExcPending
	if IF != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	if 1 < uint64(hK+-1) {
		goto bM
	}
	ls = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	lt = float64(0)
	if base.F64_gt(ls, lt)|base.F64_lt(ls, lt) == 1 {
		goto y
	}
n:
	kq = au + 1
	if dq != kq {
		at = at + 12
		au = kq
		ds = ds + 8
		goto bH
	}
c:
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h6
	*(*int64)(unsafe.Add(a, uint32(l0))) = h6
	m.G0 = b + 9920
	return
X:
	hT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = hT
	zq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = zq
	kr = 0
	hU = hT & 4294967295
	if hU != 7 {
		b9 = kr
		goto ab
	}
	KM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bp = base.I32_trunc_sat_f64_u(KM)
	ks = X + bp
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(ks)+6)))
	if b8 == 0 {
		b9 = bp
		goto ab
	}
	zr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = zs
	IZ = Fn1158(m, b+416)
	a = m.M
	I0 = m.ExcPending
	if I0 != 0 {
		goto a
	}
	if IZ != 0 {
		b9 = bp
		goto ab
	}
	I1 = 0
	I2 = *(*int32)(unsafe.Add(a, _consts[55]))
	I3 = *(*int32)(unsafe.Add(a, _consts[148]))
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(I2+I3+b8*24)+22)))
	if I4 == 0 {
		goto bN
	}
	b9 = bp
ab:
	zt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = zu
	Fn1005(m, b+9120, b+400)
	a = m.M
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = zw
	ly = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	I6 = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(ly))))
	kt = kr
	dw = b9
	ca = 65536
	dx = I6
	lz = ly
bO:
	Jc = *(*int32)(unsafe.Add(a, _consts[151]))
	if dx == 0 {
		goto c
	}
	ku = X + dw
	dy = X + base.I32_trunc_sat_f64_u(lz)
	Jd = 0
	Je = *(*int32)(unsafe.Add(a, _consts[59]))
	av = kt + X + 9
	aw = Jd
	dz = X
	J = 0
bP:
	if ca != 65536 {
		goto bQ
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(Jf) <= uint32(aw) {
		goto ac
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	if uint32(Jg) <= uint32(aw) {
		goto ac
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(dz+Jh)))
	if aO == 0 {
		goto ac
	}
	if 18444492273895866367 < uint64(aO) {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aO
ad:
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = zy
bS:
	Jk = int32(*(*uint16)(unsafe.Add(a, uint32(ku)+6)))
	if ca == Jk {
		goto z
	}
	if hU != 7 {
		goto bT
	}
	Jl = *(*int32)(unsafe.Add(a, _consts[151]))
	if Jl == Jc {
		goto z
	}
bT:
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = zC
	Fn1523(m, b+7296, b+384, b+368)
	a = m.M
	Jm = m.ExcPending
	if Jm != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	if 1 < uint64(hX+-1) {
		goto bU
	}
	lA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	lB = float64(0)
	if base.F64_gt(lA, lB)|base.F64_lt(lA, lB) == 1 {
		goto z
	}
	N = J
l:
	kC = aw + 1
	if dx != kC {
		av = av + 12
		aw = kC
		dz = dz + 8
		J = N
		goto bP
	}
	goto c
g:
	X = K
	dF = float64(0)
	goto X
aJ:
	hD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = hD
	hE = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = hD
	x9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ya
	Fn278(m, b+9120, l1, b+5440, b+5424)
	a = m.M
	If = m.ExcPending
	if If != 0 {
		goto a
	}
	K = c
	goto g
bV:
	hB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = hB
	hC = 4665051914793123840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = hC
	x7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = x8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = hB
	Ie = Fn2594(m, b+5472, b+5456)
	a = m.M
	if Ie == 0 {
		goto b
	}
	goto aJ
h:
	hk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = hk
	wK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = wK
	jU = 0
	hl = hk & 4294967295
	if hl != 7 {
		b1 = jU
		goto ae
	}
	Kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bn = base.I32_trunc_sat_f64_u(Kx)
	jV = c + bn
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(jV)+6)))
	if b0 == 0 {
		b1 = bn
		goto ae
	}
	wL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = wM
	Hk = Fn1158(m, b+2704)
	a = m.M
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	if Hk != 0 {
		b1 = bn
		goto ae
	}
	Hm = 0
	Hn = *(*int32)(unsafe.Add(a, _consts[55]))
	Ho = *(*int32)(unsafe.Add(a, _consts[148]))
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(Hn+Ho+b0*24)+22)))
	if Hp == 0 {
		goto bW
	}
	b1 = bn
ae:
	wN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = wO
	Fn1005(m, b+9120, b+2688)
	a = m.M
	Hq = m.ExcPending
	if Hq != 0 {
		goto a
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = wQ
	Ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	jW = base.I32_trunc_sat_f64_u(Ky)
	Hr = *(*int32)(unsafe.Add(a, uint32(c+jW)))
	jX = jU
	jY = jW
	dh = b1
	b2 = 65536
	di = Hr
bX:
	Hx = *(*int32)(unsafe.Add(a, _consts[151]))
	if di == 0 {
		goto c
	}
	dj = c + jY
	jZ = c + dh
	Hy = 0
	Hz = *(*int32)(unsafe.Add(a, _consts[59]))
	ar = jX + c + 9
	as = Hy
	dk = c
	H = 0
bY:
	if b2 != 65536 {
		goto bZ
	}
	HA = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(HA) <= uint32(as) {
		goto af
	}
	HB = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	if uint32(HB) <= uint32(as) {
		goto af
	}
	HC = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(dk+HC)))
	if aK == 0 {
		goto af
	}
	if 18444492273895866367 < uint64(aK) {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aK
ag:
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = wS
b1:
	HF = int32(*(*uint16)(unsafe.Add(a, uint32(jZ)+6)))
	if b2 == HF {
		goto A
	}
	if hl != 7 {
		goto b2
	}
	HG = *(*int32)(unsafe.Add(a, _consts[151]))
	if HG == Hx {
		goto A
	}
b2:
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = wW
	Fn1523(m, b+7584, b+2672, b+2656)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	if 1 < uint64(ho+-1) {
		goto b3
	}
	lm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	ln = float64(0)
	if base.F64_gt(lm, ln)|base.F64_lt(lm, ln) == 1 {
		goto A
	}
	L = H
m:
	j6 = as + 1
	if di != j6 {
		ar = ar + 12
		as = j6
		dk = dk + 8
		H = L
		goto bY
	}
	goto c
ah:
	hg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = hg
	hh = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hg
	wG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = wH
	Fn278(m, b+9120, l1, b+2896, b+2880)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
	hi = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = hi
	hj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hj
	wI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = wJ
	Fn278(m, b+9120, l1, b+2864, b+2848)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
		goto a
	}
	goto h
b4:
	he = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = he
	hf = 4674738612233830400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = hf
	wE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = he
	Hh = Fn2594(m, b+4656, b+4640)
	a = m.M
	if Hh == 0 {
		goto b
	}
	goto ah
b5:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = gw
	gx = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gw
	uD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = uE
	Fn278(m, b+9120, l1, b+2032, b+2016)
	a = m.M
	FX = m.ExcPending
	if FX != 0 {
		goto a
	}
	gy = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = gy
	gz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gz
	uF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = uG
	Fn278(m, b+9120, l1, b+2000, b+1984)
	a = m.M
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	gA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = gA
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = gC
	uH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = uH
	jy = 0
	gD = gC & 4294967295
	if gD != 7 {
		bW = jy
		goto ai
	}
	Ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bl = base.I32_trunc_sat_f64_u(Ko)
	jz = c + bl
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(jz)+6)))
	if bV == 0 {
		bW = bl
		goto ai
	}
	uI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = uJ
	FZ = Fn1158(m, b+1968)
	a = m.M
	F0 = m.ExcPending
	if F0 != 0 {
		goto a
	}
	if FZ != 0 {
		bW = bl
		goto ai
	}
	F1 = 0
	F2 = *(*int32)(unsafe.Add(a, _consts[55]))
	F3 = *(*int32)(unsafe.Add(a, _consts[148]))
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(F2+F3+bV*24)+22)))
	if F4 == 0 {
		goto b6
	}
	bW = bl
ai:
	uK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = uL
	Fn1005(m, b+9840, b+1952)
	a = m.M
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	Kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	jA = base.I32_trunc_sat_f64_u(Kp)
	F6 = *(*int32)(unsafe.Add(a, uint32(c+jA)))
	jB = jy
	jC = jA
	c9 = bW
	bX = 65536
	da = F6
b7:
	Gc = *(*int32)(unsafe.Add(a, _consts[151]))
	if da != 0 {
		goto b8
	}
	lb = float64(0)
	cu = 0
	cb = lb
	li = lb
b9:
	gX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = gX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = li
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = cb
	lj = float64(0)
	if base.F64_gt(cb, lj)|base.F64_lt(cb, lj) == 1 {
		goto ca
	}
	g2 = cu
cb:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(g3+-1) {
		goto cc
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	ll = float64(0)
	if base.F64_gt(lk, ll)|base.F64_lt(lk, ll) == 1 {
		goto aK
	}
	goto c
cd:
	ga = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = ga
	gb = 4680882133454028800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = gb
	sF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ga
	E0 = Fn2594(m, b+5408, b+5392)
	a = m.M
	if E0 == 0 {
		goto b4
	}
	gc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = gc
	gd = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = gc
	sH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = sI
	Fn278(m, b+9120, l1, b+5376, b+5360)
	a = m.M
	E1 = m.ExcPending
	if E1 != 0 {
		goto a
	}
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = co
	by = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = by
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ge
	sJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = sJ
	jk = 0
	gf = ge & 4294967295
	if gf != by {
		bT = jk
		goto aj
	}
	Ke = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bk = base.I32_trunc_sat_f64_u(Ke)
	jl = c + bk
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(jl)+6)))
	if bS == 0 {
		bT = bk
		goto aj
	}
	sK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = sL
	E2 = Fn1158(m, b+5344)
	a = m.M
	E3 = m.ExcPending
	if E3 != 0 {
		goto a
	}
	if E2 != 0 {
		bT = bk
		goto aj
	}
	E4 = 0
	E5 = *(*int32)(unsafe.Add(a, _consts[55]))
	E6 = *(*int32)(unsafe.Add(a, _consts[148]))
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(E5+E6+bS*24)+22)))
	if E7 == 0 {
		goto ce
	}
	bT = bk
aj:
	sM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = sN
	Fn1005(m, b+9120, b+5328)
	a = m.M
	E8 = m.ExcPending
	if E8 != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = sP
	Kf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	jm = base.I32_trunc_sat_f64_u(Kf)
	E9 = *(*int32)(unsafe.Add(a, uint32(c+jm)))
	jn = jk
	jo = jm
	cZ = bT
	bU = 65536
	c0 = E9
cf:
	Ff = *(*int32)(unsafe.Add(a, _consts[151]))
	if c0 == 0 {
		goto cg
	}
	c1 = c + jo
	jp = c + cZ
	Fg = 0
	Fh = *(*int32)(unsafe.Add(a, _consts[59]))
	an = jn + c + 9
	ao = Fg
	c2 = c
	l = 0
ch:
	if bU != 65536 {
		goto ci
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(Fi) <= uint32(ao) {
		goto ak
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if uint32(Fj) <= uint32(ao) {
		goto ak
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(c2+Fk)))
	if aG == 0 {
		goto ak
	}
	if 18444492273895866367 < uint64(aG) {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aG
al:
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = sR
ck:
	Fn = int32(*(*uint16)(unsafe.Add(a, uint32(jp)+6)))
	if bU == Fn {
		goto B
	}
	if gf != 7 {
		goto cl
	}
	Fo = *(*int32)(unsafe.Add(a, _consts[151]))
	if Fo == Ff {
		goto B
	}
cl:
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = sV
	Fn1523(m, b+8272, b+5312, b+5296)
	a = m.M
	Fp = m.ExcPending
	if Fp != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	if 1 < uint64(gi+-1) {
		goto cm
	}
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	k1 = float64(0)
	if base.F64_gt(k0, k1)|base.F64_lt(k0, k1) == 1 {
		goto B
	}
	s = l
i:
	jw = ao + 1
	if c0 != jw {
		an = an + 12
		ao = jw
		c2 = c2 + 8
		l = s
		goto ch
	}
cg:
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ue
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(gp+-1) {
		goto cn
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	k6 = float64(0)
	c6 = base.F64_gt(k5, k6) | base.F64_lt(k5, k6)
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_s(c6)
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if FQ == 0 {
		goto co
	}
	uh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uk
	Fn1531(m, b+9824, b+4848, 92168, b+4832, 1202408, 1)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gq == 0 {
		goto aM
	}
	if gq != 7 {
		goto cp
	}
	Km = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Km) == 0 {
		goto aM
	}
cp:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(gr+-1) {
		goto cq
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	k8 = float64(0)
	c7 = base.F64_gt(k7, k8) | base.F64_lt(k7, k8)
aN:
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = bz
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_s(c7)
	un = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = un
	uo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = up
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bz
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = bz
	Fn156(m, b+9856, l1, b+4800, b+4784, b+4768, b+4752)
	a = m.M
	FT = m.ExcPending
	if FT != 0 {
		goto a
	}
	goto c
cr:
	fH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = fH
	fI = 4681147115756322816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fI
	q0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = fH
	DS = Fn2594(m, b+7120, b+7104)
	a = m.M
	if DS == 0 {
		goto b
	}
	fJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = fJ
	fK = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = fJ
	q2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = q3
	Fn278(m, b+9120, l1, b+7088, b+7072)
	a = m.M
	DT = m.ExcPending
	if DT != 0 {
		goto a
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ck
	bx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = bx
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = fL
	q4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = q4
	iY = 0
	fM = fL & 4294967295
	if fM != bx {
		bO = iY
		goto am
	}
	J5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bh = base.I32_trunc_sat_f64_u(J5)
	iZ = c + bh
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(iZ)+6)))
	if bN == 0 {
		bO = bh
		goto am
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = q6
	DU = Fn1158(m, b+7056)
	a = m.M
	DV = m.ExcPending
	if DV != 0 {
		goto a
	}
	if DU != 0 {
		bO = bh
		goto am
	}
	DW = 0
	DX = *(*int32)(unsafe.Add(a, _consts[55]))
	DY = *(*int32)(unsafe.Add(a, _consts[148]))
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(DX+DY+bN*24)+22)))
	if DZ == 0 {
		goto cs
	}
	bO = bh
am:
	q7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = q8
	Fn1005(m, b+9120, b+7040)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ra
	J6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	i0 = base.I32_trunc_sat_f64_u(J6)
	D1 = *(*int32)(unsafe.Add(a, uint32(c+i0)))
	i1 = iY
	i2 = i0
	cR = bO
	bP = 65536
	cS = D1
ct:
	D7 = *(*int32)(unsafe.Add(a, _consts[151]))
	if cS == 0 {
		goto cu
	}
	cT = c + i2
	i3 = c + cR
	D8 = 0
	D9 = *(*int32)(unsafe.Add(a, _consts[59]))
	al = i1 + c + 9
	am = D8
	cU = c
	i = 0
cv:
	if bP != 65536 {
		goto cw
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(Ea) <= uint32(am) {
		goto an
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if uint32(Eb) <= uint32(am) {
		goto an
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	aE = *(*int64)(unsafe.Add(a, uint32(cU+Ec)))
	if aE == 0 {
		goto an
	}
	if 18444492273895866367 < uint64(aE) {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aE
ao:
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = rc
cy:
	Ef = int32(*(*uint16)(unsafe.Add(a, uint32(i3)+6)))
	if bP == Ef {
		goto C
	}
	if fM != 7 {
		goto cz
	}
	Eg = *(*int32)(unsafe.Add(a, _consts[151]))
	if Eg == D7 {
		goto C
	}
cz:
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = rg
	Fn1523(m, b+8144, b+7024, b+7008)
	a = m.M
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	if 1 < uint64(fP+-1) {
		goto cA
	}
	kV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	kW = float64(0)
	if base.F64_gt(kV, kW)|base.F64_lt(kV, kW) == 1 {
		goto C
	}
	j = i
f:
	jj = am + 1
	if cS != jj {
		al = al + 12
		am = jj
		cU = cU + 8
		i = j
		goto cv
	}
cu:
	sx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = sE
	Fn734(m, b+9120, l1, b+6336, b+6320, b+6304, b+6288)
	a = m.M
	EZ = m.ExcPending
	if EZ != 0 {
		goto a
	}
	goto c
cB:
	fr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = fr
	fs = 4681440685360939008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = fs
	pq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = fr
	CV = Fn2594(m, b+6048, b+6032)
	a = m.M
	if CV == 0 {
		goto bV
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ft
	ps = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ps
	iH = 0
	fu = ft & 4294967295
	if fu != 7 {
		bL = iH
		goto ap
	}
	JV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bg = base.I32_trunc_sat_f64_u(JV)
	iI = c + bg
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(iI)+6)))
	if bK == 0 {
		bL = bg
		goto ap
	}
	pt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = pu
	CW = Fn1158(m, b+6016)
	a = m.M
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	if CW != 0 {
		bL = bg
		goto ap
	}
	CY = 0
	CZ = *(*int32)(unsafe.Add(a, _consts[55]))
	C0 = *(*int32)(unsafe.Add(a, _consts[148]))
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(CZ+C0+bK*24)+22)))
	if C1 == 0 {
		goto cC
	}
	bL = bg
ap:
	pv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = pw
	Fn1005(m, b+9120, b+6000)
	a = m.M
	C2 = m.ExcPending
	if C2 != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = py
	JW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	iJ = base.I32_trunc_sat_f64_u(JW)
	C3 = *(*int32)(unsafe.Add(a, uint32(c+iJ)))
	iK = iH
	iL = iJ
	cJ = bL
	bM = 65536
	cK = C3
cD:
	C9 = *(*int32)(unsafe.Add(a, _consts[151]))
	if cK == 0 {
		goto c
	}
	cL = c + iL
	iM = c + cJ
	Da = 0
	Db = *(*int32)(unsafe.Add(a, _consts[59]))
	aj = iK + c + 9
	ak = Da
	cM = c
	r = 0
cE:
	if bM != 65536 {
		goto cF
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if uint32(Dc) <= uint32(ak) {
		goto aq
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if uint32(Dd) <= uint32(ak) {
		goto aq
	}
	De = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aB = *(*int64)(unsafe.Add(a, uint32(cM+De)))
	if aB == 0 {
		goto aq
	}
	if 18444492273895866367 < uint64(aB) {
		goto cG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aB
ar:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pA
cH:
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(iM)+6)))
	if bM == Dh {
		goto D
	}
	if fu != 7 {
		goto cI
	}
	Di = *(*int32)(unsafe.Add(a, _consts[151]))
	if Di == C9 {
		goto D
	}
cI:
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = pE
	Fn1523(m, b+7856, b+5984, b+5968)
	a = m.M
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	if 1 < uint64(fx+-1) {
		goto cJ
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	kM = float64(0)
	if base.F64_gt(kL, kM)|base.F64_lt(kL, kM) == 1 {
		goto D
	}
	E = r
k:
	iX = ak + 1
	if cK != iX {
		aj = aj + 12
		ak = iX
		cM = cM + 8
		r = E
		goto cE
	}
	goto c
cK:
	fh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = fh
	fi = 4681441784872566784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = fi
	pg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = fh
	CQ = Fn2594(m, b+6208, b+6192)
	a = m.M
	if CQ == 0 {
		goto b
	}
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = fj
	fk = 4680872237849378816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fj
	pi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = pj
	Fn278(m, b+9120, l1, b+6176, b+6160)
	a = m.M
	CR = m.ExcPending
	if CR != 0 {
		goto a
	}
	fl = 4680879934430773248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = fl
	fm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = fm
	pk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = pl
	Fn278(m, b+9120, l1, b+6144, b+6128)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	fn = 4680876635895889920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = fn
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = fo
	pm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = pn
	Fn278(m, b+9120, l1, b+6112, b+6096)
	a = m.M
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	fp = 4680886531500539904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = fp
	fq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = fq
	po = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = pp
	Fn278(m, b+9120, l1, b+6080, b+6064)
	a = m.M
	CU = m.ExcPending
	if CU != 0 {
		goto a
	}
	K = c
	goto g
cL:
	ff = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ff
	fg = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = fg
	pe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = ff
	CP = Fn2594(m, b+6240, b+6224)
	a = m.M
	if CP == 0 {
		goto b
	}
	goto aJ
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 0
	bJ = c + l1
	dD = base.F64_convert_i32_u(l1)
	aZ = float64(0)
cM:
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = oA
	fa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = fa
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+1968)))
	kI = *(*float64)(unsafe.Add(a, uint32(bJ)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = fb
	if fb != 72 {
		goto cN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 1
	CD = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kI))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(CD)
cO:
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if oF != 1 {
		goto cP
	}
	JT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if base.F64_lt(aZ, JT) != 0 {
		goto aP
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dD
	X = c
	dF = dD
	goto X
cR:
	e8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = e8
	e9 = 4681434088291172352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = e9
	oy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e8
	CC = Fn2594(m, b+4496, b+4480)
	a = m.M
	if CC == 0 {
		goto b
	}
	goto aO
cS:
	e2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = e2
	e3 = 4681436287314427904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = e3
	os = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e2
	Cz = Fn2594(m, b+3216, b+3200)
	a = m.M
	if Cz == 0 {
		goto b
	}
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = e4
	e5 = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = e4
	ou = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ov
	Fn278(m, b+9120, l1, b+3184, b+3168)
	a = m.M
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	e6 = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = e6
	e7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = e7
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ox
	Fn278(m, b+9120, l1, b+3152, b+3136)
	a = m.M
	CB = m.ExcPending
	if CB != 0 {
		goto a
	}
	K = c
	goto g
cT:
	e0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = e0
	e1 = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = e1
	oq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = or
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e0
	Cy = Fn2594(m, b+2928, b+2912)
	a = m.M
	if Cy == 0 {
		goto b
	}
	goto ah
cU:
	eY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = eY
	eZ = 4681429140488847360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = eZ
	oo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eY
	Cx = Fn2594(m, b+2064, b+2048)
	a = m.M
	if Cx != 0 {
		goto b5
	}
	goto b
cV:
	ek = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = ek
	el = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = el
	mo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ek
	Bf = Fn2594(m, b+4272, b+4256)
	a = m.M
	if Bf == 0 {
		goto cS
	}
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = em
	en = 4680915118802862080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = em
	mq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = mr
	Fn278(m, b+9120, l1, b+4240, b+4224)
	a = m.M
	Bg = m.ExcPending
	if Bg != 0 {
		goto a
	}
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = a0
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ax
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ms
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = eo
	ih = 0
	ep = eo & 4294967295
	if ep != ax {
		bF = ih
		goto as
	}
	JK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	bf = base.I32_trunc_sat_f64_u(JK)
	ii = c + bf
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(ii)+6)))
	if bE == 0 {
		bF = bf
		goto as
	}
	mt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = mu
	Bh = Fn1158(m, b+4208)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	if Bh != 0 {
		bF = bf
		goto as
	}
	Bj = 0
	Bk = *(*int32)(unsafe.Add(a, _consts[55]))
	Bl = *(*int32)(unsafe.Add(a, _consts[148]))
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(Bk+Bl+bE*24)+22)))
	if Bm == 0 {
		goto cW
	}
	bF = bf
as:
	mv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = mw
	Fn1005(m, b+9120, b+4192)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = my
	JL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	ij = base.I32_trunc_sat_f64_u(JL)
	Bo = *(*int32)(unsafe.Add(a, uint32(c+ij)))
	ik = ih
	il = ij
	cz = bF
	bG = 65536
	cA = Bo
cX:
	Bu = *(*int32)(unsafe.Add(a, _consts[151]))
	if cA == 0 {
		goto cY
	}
	cB = c + il
	im = c + cz
	Bv = 0
	Bw = *(*int32)(unsafe.Add(a, _consts[59]))
	ag = ik + c + 9
	ah = Bv
	cC = c
	f = 0
cZ:
	if bG != 65536 {
		goto c0
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(Bx) <= uint32(ah) {
		goto at
	}
	By = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if uint32(By) <= uint32(ah) {
		goto at
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ay = *(*int64)(unsafe.Add(a, uint32(cC+Bz)))
	if ay == 0 {
		goto at
	}
	if 18444492273895866367 < uint64(ay) {
		goto c1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = ay
au:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = mA
c2:
	BC = int32(*(*uint16)(unsafe.Add(a, uint32(im)+6)))
	if bG == BC {
		goto E
	}
	if ep != 7 {
		goto c3
	}
	BD = *(*int32)(unsafe.Add(a, _consts[151]))
	if BD == Bu {
		goto E
	}
c3:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = mE
	Fn1523(m, b+8656, b+4176, b+4160)
	a = m.M
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	if 1 < uint64(es+-1) {
		goto c4
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	kE = float64(0)
	if base.F64_gt(kD, kE)|base.F64_lt(kD, kE) == 1 {
		goto E
	}
	g = f
d:
	iE = ah + 1
	if cA != iE {
		ag = ag + 12
		ah = iE
		cC = cC + 8
		f = g
		goto cZ
	}
cY:
	eW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = eW
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = eX
	oa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = eX
	Fn732(m, b+9120, l1, b+3344, b+3328, b+3312, b+3296, b+3280, b+3264, b+3248, b+3232)
	a = m.M
	Cw = m.ExcPending
	if Cw != 0 {
		goto a
	}
	goto c
bB:
	if Y != 195 {
		goto c5
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ig = Bb
c6:
	if ig != 100 {
		goto b
	}
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = eg
	eh = 4681446182919077888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = eh
	mk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = eg
	Bd = Fn2594(m, b+7216, b+7200)
	a = m.M
	if Bd == 0 {
		goto b
	}
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = ei
	ej = 4680879934430773248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = ei
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = mn
	Fn278(m, b+9120, l1, b+7184, b+7168)
	a = m.M
	Be = m.ExcPending
	if Be != 0 {
		goto a
	}
	K = c
	goto g
bC:
	if Y != 195 {
		goto c7
	}
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ie = A8
c8:
	switch ie&65535 + -109 {
	case 0:
		goto c9
	default:
		goto b
	case 7:
		goto cr
	}
bA:
	if Y != 195 {
		goto da
	}
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	id = A5
db:
	switch id&65535 + -100 {
	case 0:
		goto cK
	default:
		goto b
	case 5:
		goto cL
	case 7:
		goto dc
	case 11:
		goto cB
	case 15:
		goto cd
	}
bz:
	if Y != 195 {
		goto dd
	}
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ic = AZ
de:
	switch ic&65535 + -97 {
	case 0:
		goto df
	default:
		goto b
	case 4:
		goto dg
	case 8:
		goto cV
	case 15:
		goto dh
	case 19:
		goto di
	case 21:
		goto cR
	}
bw:
	if Y != 195 {
		goto dj
	}
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ib = AU
dk:
	switch ib&65535 + -98 {
	case 0:
		goto dl
	default:
		goto b
	case 6:
		goto dm
	case 10:
		goto dn
	}
bv:
	if Y != 195 {
		goto do
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	h9 = AS
dp:
	ia = h9&65535 + -97
	if 15 < uint32(ia) {
		goto b
	}
	if int32(1)<<(uint(ia)%32)&32833 != 0 {
		K = c
		goto g
	}
	goto b
by:
	if Y != 195 {
		goto dq
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	h8 = AL
dr:
	switch h8&65535 + -97 {
	case 0:
		goto ds
	case 1:
		goto dt
	default:
		goto b
	case 11:
		goto cT
	case 12:
		goto du
	case 15:
		goto dv
	case 18:
		goto dw
	}
bx:
	if Y != 195 {
		goto dx
	}
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	h7 = AF
dy:
	switch h7&65535 + -99 {
	case 0:
		goto dz
	case 1:
		goto dA
	default:
		goto b
	case 6:
		goto cU
	case 16:
		goto dB
	case 20:
		goto dC
	}
dx:
	AG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	h7 = AG
	goto dy
dC:
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = dM
	dN = 4681430240000475136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = dN
	lL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dM
	AK = Fn2594(m, b+2768, b+2752)
	a = m.M
	if AK != 0 {
		goto h
	}
	goto b
dz:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = dK
	dL = 4681429690244661248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = dL
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dK
	AJ = Fn2594(m, b+2736, b+2720)
	a = m.M
	if AJ != 0 {
		goto h
	}
	goto b
dB:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = dI
	dJ = 4681428590733033472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = dJ
	lH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dI
	AI = Fn2594(m, b+896, b+880)
	a = m.M
	if AI != 0 {
		K = c
		goto g
	}
	goto b
dA:
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = dG
	dH = 4680659482349404160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = dH
	lF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dG
	AH = Fn2594(m, b+864, b+848)
	a = m.M
	if AH != 0 {
		K = c
		goto g
	}
	goto b
dq:
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	h8 = AM
	goto dr
du:
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = dW
	dX = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = dX
	lV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dW
	AR = Fn2594(m, b+3024, b+3008)
	a = m.M
	if AR != 0 {
		goto h
	}
	goto b
dt:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = dU
	dV = 4681431889267916800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = dV
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dU
	AQ = Fn2594(m, b+2992, b+2976)
	a = m.M
	if AQ != 0 {
		goto h
	}
	goto b
ds:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = dS
	dT = 4681431339512102912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = dT
	lR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dS
	AP = Fn2594(m, b+2960, b+2944)
	a = m.M
	if AP != 0 {
		goto h
	}
	goto b
dv:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = dQ
	dR = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = dR
	lP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dQ
	AO = Fn2594(m, b+2832, b+2816)
	a = m.M
	if AO != 0 {
		K = c
		goto g
	}
	goto b
dw:
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = dO
	dP = 4681097087977259008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = dP
	lN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dO
	AN = Fn2594(m, b+2800, b+2784)
	a = m.M
	if AN != 0 {
		K = c
		goto g
	}
	goto b
do:
	AT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	h9 = AT
	goto dp
dj:
	AV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ib = AV
	goto dk
dm:
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = d2
	d3 = 4681433538535358464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = d3
	l6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d2
	AY = Fn2594(m, b+3120, b+3104)
	a = m.M
	if AY != 0 {
		goto h
	}
	goto b
dl:
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = d0
	d1 = 4681432988779544576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = d1
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d0
	AX = Fn2594(m, b+3088, b+3072)
	a = m.M
	if AX != 0 {
		goto h
	}
	goto b
dn:
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = dY
	dZ = 4681432439023730688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = dZ
	lX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dY
	AW = Fn2594(m, b+3056, b+3040)
	a = m.M
	if AW != 0 {
		K = c
		goto g
	}
	goto b
dd:
	A0 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ic = A0
	goto de
di:
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = ea
	eb = 4681439585849311232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = eb
	me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ea
	A4 = Fn2594(m, b+4624, b+4608)
	a = m.M
	if A4 != 0 {
		goto h
	}
	goto b
dh:
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = d8
	d9 = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = d9
	mc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d8
	A3 = Fn2594(m, b+4592, b+4576)
	a = m.M
	if A3 != 0 {
		goto h
	}
	goto b
dg:
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = d6
	d7 = 4681437386826055680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = d7
	ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d6
	A2 = Fn2594(m, b+4560, b+4544)
	a = m.M
	if A2 != 0 {
		goto ah
	}
	goto b
df:
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = d4
	d5 = 4681435187802800128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = d5
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d4
	A1 = Fn2594(m, b+4528, b+4512)
	a = m.M
	if A1 != 0 {
		goto aO
	}
	goto b
da:
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	id = A6
	goto db
dc:
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = ec
	ed = 4681443983895822336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = ed
	mg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = ec
	A7 = Fn2594(m, b+6272, b+6256)
	a = m.M
	if A7 != 0 {
		goto h
	}
	goto b
c7:
	A9 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ie = A9
	goto c8
c9:
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = ee
	ef = 4681445083407450112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = ef
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = ee
	Ba = Fn2594(m, b+7152, b+7136)
	a = m.M
	if Ba != 0 {
		goto h
	}
	goto b
c5:
	Bc = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ig = Bc
	goto c6
a:
	return
cW:
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(ii))))
	Bq = 0
	Br = *(*int32)(unsafe.Add(a, _consts[55]))
	Bs = *(*int32)(unsafe.Add(a, _consts[148]))
	Bt = *(*int32)(unsafe.Add(a, uint32(Br+Bs+bE*24)+8))
	ik = Bt + 8
	il = 0
	cz = bf
	bG = bE
	cA = Bp
	goto cX
at:
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = er
	goto au
c0:
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-1))))
	if BA&4 == 0 {
		g = f
		goto d
	}
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eq == 5 {
		g = f
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = eq
	BB = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(BB)
	goto c2
c1:
	if ay&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ay)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(ay)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ay))
	goto au
E:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = mK
	Fn2612(m, b+9120, b+4128, 67016, 1471544)
	a = m.M
	BG = m.ExcPending
	if BG != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = cc
	mL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = mO
	Fn1682(m, b+9120, b+4112, b+4096, b+4080)
	a = m.M
	BH = m.ExcPending
	if BH != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ce
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = mP
	if 1 < uint64(ce+-1) {
		goto dD
	}
	kF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	kG = float64(0)
	if base.F64_gt(kF, kG)|base.F64_lt(kF, kG) == 1 {
		goto aQ
	}
	g = f
	goto d
c4:
	if es == 0 {
		g = f
		goto d
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = mG
	BF = Fn2487(m, b+4144)
	a = m.M
	if BF == 0 {
		g = f
		goto d
	}
	goto E
aQ:
	cD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cD == 72 {
		goto dE
	}
	if cD != 7 {
		goto dF
	}
	JM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cz != base.I32_trunc_sat_f64_u(JM) {
		goto q
	}
	BJ = int32(*(*uint16)(unsafe.Add(a, uint32(im)+6)))
	if bG != BJ {
		goto q
	}
	BK = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	JN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if BK != base.I32_trunc_sat_f64_u(JN) {
		goto q
	}
	BL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if BL != BM {
		goto q
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-1))))
	if BN&1 != 0 {
		goto q
	}
	mS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mT
	BO = m.G0
	t = BO - 48
	m.G0 = t
	in = *(*int32)(unsafe.Add(a, _consts[55]))
	JO = *(*float64)(unsafe.Add(a, uint32(b+4000)))
	io = in + base.I32_trunc_sat_f64_u(JO)
	BP = *(*int32)(unsafe.Add(a, uint32(io)+12))
	cE = in + BP
	BQ = int32(*(*uint16)(unsafe.Add(a, uint32(io)+6)))
	if BQ != 0 {
		goto dG
	}
	ip = cE + ah*20
	kH = *(*float64)(unsafe.Add(a, uint32(ip)+8))
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(ip)+17)))
	if a5 != 58 {
		goto dH
	}
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = a5
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = kH
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = a5
	et = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = et
	*(*int64)(unsafe.Add(a, uint32(t))) = et
	Fn2591(m, t+32, t)
	a = m.M
	mU = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = mV
aR:
	m.G0 = t + 48
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = mY
dI:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if ex == 0 {
		g = f
		goto d
	}
	if ex != 7 {
		goto dJ
	}
	JR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if base.I32_trunc_sat_f64_u(JR) == 0 {
		g = f
		goto d
	}
dJ:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if ai|128 != 195 {
		goto e
	}
	JS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	k = c + base.I32_trunc_sat_f64_u(JS)
	BY = *(*int32)(unsafe.Add(a, uint32(k)))
	switch BY + -4 {
	case 0:
		goto dK
	case 1:
		goto dL
	default:
	case 3:
		goto dM
	case 4:
		goto dN
	case 8:
		goto dO
	case 10:
		goto dP
	case 19:
		goto dQ
	}
e:
	if f == 6 {
		goto dR
	}
	Ct = Fn2579(m, Bw+701, l1)
	a = m.M
	Cu = m.ExcPending
	if Cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(Ct)
dR:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = O
	eV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = O
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = O
	nY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = O
	Fn846(m, b+9120, b+3488, l1, b+3472, b+3456, b+3440, b+3424, b+3408, b+3392, b+3376, b+3360)
	a = m.M
	Cv = m.ExcPending
	if Cv != 0 {
		goto a
	}
	g = 6
	goto d
dD:
	if ce == 0 {
		g = f
		goto d
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = mR
	BI = Fn2487(m, b+4064)
	a = m.M
	if BI == 0 {
		g = f
		goto d
	}
	goto aQ
F:
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = nq
	goto dI
G:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ev
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = nj
	if base.I32_wrap_i64(ev) != 0 {
		goto dS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = base.F64_convert_i32_u(is)
	ew = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ew
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = nk
	Fn1583(m, b+9120, b+4016, aQ)
	a = m.M
	BX = m.ExcPending
	if BX != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = nm
dS:
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = no
	goto F
av:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = eu
	goto G
q:
	nd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ng
	Fn1683(m, b+9120, b+3984, b+3968)
	a = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = ni
	goto F
dF:
	if cD&-129 != 67 {
		goto q
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if m6 != 1 {
		goto q
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = na
	Fn1086(m, b+9120, b+3952, b+3936)
	a = m.M
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = nc
	goto F
dE:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if mZ != 1 {
		goto q
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.F64_gt(bq, float64(-1)) == 0 {
		goto aS
	}
	if base.F64_lt(bq, float64(4.294967296e+09)) == 0 {
		goto aS
	}
	aQ = base.I32_trunc_sat_f64_u(bq)
dT:
	if 2147483646 < uint32(aQ) {
		goto aT
	}
	if base.F64_ne(bq, base.F64_convert_i32_u(aQ)) != 0 {
		goto aT
	}
	JQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	is = base.I32_trunc_sat_f64_u(JQ)
	cF = c + is
	BR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(BR) <= uint32(aQ) {
		goto av
	}
	BS = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if uint32(BS) <= uint32(aQ) {
		goto av
	}
	BT = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	az = *(*int64)(unsafe.Add(a, uint32(c+BT+aQ<<3)))
	if az == 0 {
		goto av
	}
	if 18444492273895866367 < uint64(az) {
		goto dU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = az
	goto G
dG:
	iq = ah << 3
	mW = int64(*(*uint8)(unsafe.Add(a, uint32(cE+ah+iq&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = mW
	JP = *(*float64)(unsafe.Add(a, uint32(cE+iq+ah&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = JP
	goto aR
dH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = kH
	goto aR
aS:
	if base.F64_gt(bq, float64(0)) != 0 {
		goto dV
	}
	ir = 0
dW:
	aQ = ir
	goto dT
dV:
	ir = -1
	goto dW
aT:
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = m3
	Fn1683(m, b+9120, b+4048, b+4032)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = m5
	goto F
dU:
	if az&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(az)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(az)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(az))
	goto G
dX:
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = n9
	g = f
	goto d
dY:
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = eT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = nV
	eU = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = eT
	Cs = Fn2594(m, b+3520, b+3504)
	a = m.M
	if Cs != 0 {
		goto dX
	}
	goto e
dZ:
	eR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = eR
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = nR
	eS = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eR
	Cr = Fn2594(m, b+3552, b+3536)
	a = m.M
	if Cr == 0 {
		goto e
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = nT
	g = f
	goto d
aU:
	iA = 72
	iB = int32(*(*uint8)(unsafe.Add(a, _consts[379])))
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(iB<<1)+uint32(_consts[51]))))
	cG = iB * 12
	bH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[52])))
	Cj = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[53])))
	if uint32(Cj) <= uint32(bH) {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[52]))) = bH + iC
	Ck = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*uint8)(unsafe.Add(a, uint32(Ck+int32(uint32(bH)>>4)))) = uint8(iA)
	a1 = bH
d1:
	bI = c + a1
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = a1 + 16
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(bI))) = iD
	eK = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = eK
	eL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = eK
	Fn2574(m, a1, iD, b+3856)
	a = m.M
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = nM
	Fn2575(m, a1, 1, b+3840)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = 2
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = ac
	eM = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = eM
	eN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = eN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = base.F64_convert_i32_u(a1)
	eO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = eO
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = nN
	Fn776(m, b+9120, b+3824, b+3808, b+3792, b+3776)
	a = m.M
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = eQ
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = D
	Fn984(m, b+8416, b+3760, b+3744, b+3728, b+3712)
	a = m.M
	Cp = m.ExcPending
	if Cp != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = nP
	Fn2499(m, b+3696)
	a = m.M
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	if ai != 195 {
		goto d2
	}
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	iz = Cg
d3:
	if iz != 100 {
		goto e
	}
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = eI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = nK
	eJ = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eI
	Ci = Fn2594(m, b+3920, b+3904)
	a = m.M
	if Ci == 0 {
		goto e
	}
	goto aU
dN:
	if ai != 195 {
		goto d4
	}
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	iy = Cd
d5:
	if iy != 99 {
		goto e
	}
	eG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = eG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = nI
	eH = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eG
	Cf = Fn2594(m, b+3888, b+3872)
	a = m.M
	if Cf != 0 {
		goto aU
	}
	goto e
dO:
	if ai != 195 {
		goto d6
	}
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	ix = Ca
d7:
	if ix != 100 {
		goto e
	}
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = eE
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = nE
	eF = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = eE
	Cc = Fn2594(m, b+3680, b+3664)
	a = m.M
	if Cc == 0 {
		goto e
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = nG
	g = f
	goto d
dL:
	if ai != 195 {
		goto d8
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	iw = B7
d9:
	if iw != 118 {
		goto e
	}
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = eC
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = nA
	eD = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = eC
	B9 = Fn2594(m, b+3648, b+3632)
	a = m.M
	if B9 == 0 {
		goto e
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = nC
	g = f
	goto d
dP:
	if ai != 195 {
		goto ea
	}
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	iv = B4
eb:
	if iv != 100 {
		goto e
	}
	eA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = eA
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = nw
	eB = 4681132272349347840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eA
	B6 = Fn2594(m, b+3616, b+3600)
	a = m.M
	if B6 == 0 {
		goto e
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = ny
	g = f
	goto d
dM:
	if ai != 195 {
		goto ec
	}
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	iu = B1
ed:
	if iu != 99 {
		goto e
	}
	ey = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = ey
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ns
	ez = 4681205389872594944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ey
	B3 = Fn2594(m, b+3584, b+3568)
	a = m.M
	if B3 == 0 {
		goto e
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = nu
	g = f
	goto d
dK:
	if ai != 195 {
		goto ee
	}
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	it = BZ
ef:
	switch it&65535 + -110 {
	case 0:
		goto dY
	default:
		goto e
	case 6:
		goto dZ
	}
ee:
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	it = B0
	goto ef
ec:
	B2 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	iu = B2
	goto ed
ea:
	B5 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	iv = B5
	goto eb
d8:
	B8 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	iw = B8
	goto d9
d6:
	Cb = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	ix = Cb
	goto d7
d4:
	Ce = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	iy = Ce
	goto d5
d2:
	Ch = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	iz = Ch
	goto d3
d0:
	Cl = Fn2503(m, iC, iA)
	a = m.M
	a1 = Cl
	goto d1
cN:
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = oC
	Fn1690(m, b+9120, b+4464)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = oE
	goto cO
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dD
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1968)))
	kJ = *(*float64)(unsafe.Add(a, uint32(bJ)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.I64_extend_i32_u(cH)
	if cH != 72 {
		goto eg
	}
	if base.F64_gt(aZ, float64(-1)) == 0 {
		goto aV
	}
	if base.F64_lt(aZ, float64(4.294967296e+09)) == 0 {
		goto aV
	}
	aR = base.I32_trunc_sat_f64_u(aZ)
eh:
	if 2147483646 < uint32(aR) {
		goto aW
	}
	if base.F64_ne(aZ, base.F64_convert_i32_u(aR)) != 0 {
		goto aW
	}
	iG = base.I32_trunc_sat_f64_u(kJ)
	cI = c + iG
	CH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(CH) <= uint32(aR) {
		goto aw
	}
	CI = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(CI) <= uint32(aR) {
		goto aw
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aA = *(*int64)(unsafe.Add(a, uint32(c+CJ+aR<<3)))
	if aA == 0 {
		goto aw
	}
	if 18444492273895866367 < uint64(aA) {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aA
ax:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = fd
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = o2
	if base.I32_wrap_i64(fd) != 0 {
		goto ej
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = base.F64_convert_i32_u(iG)
	fe = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = fe
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = o3
	Fn1583(m, b+9120, b+4320, aR)
	a = m.M
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = o5
ej:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = o7
ay:
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = pb
	Fn278(m, b+9120, l1, b+4304, b+4288)
	a = m.M
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = pd
	JU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	kK = base.F64_add(JU, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = kK
	aZ = kK
	goto cM
cP:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = oJ
	CF = Fn2606(m, b+4448, b+4432)
	a = m.M
	CG = m.ExcPending
	if CG != 0 {
		goto a
	}
	if CF != -1 {
		goto cQ
	}
	goto aP
aw:
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fc
	goto ax
eg:
	if cH&127 != 67 {
		goto ek
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = oT
	Fn1086(m, b+9120, b+4384, b+4368)
	a = m.M
	CL = m.ExcPending
	if CL != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = oV
	goto ay
aV:
	if base.F64_gt(aZ, float64(0)) != 0 {
		goto el
	}
	iF = 0
em:
	aR = iF
	goto eh
el:
	iF = -1
	goto em
aW:
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = oN
	Fn1683(m, b+9120, b+4352, b+4336)
	a = m.M
	CK = m.ExcPending
	if CK != 0 {
		goto a
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = oP
	goto ay
ei:
	if aA&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aA)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aA))
	goto ax
ek:
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = oZ
	Fn1683(m, b+9120, b+4416, b+4400)
	a = m.M
	CM = m.ExcPending
	if CM != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = o1
	goto ay
cC:
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	C5 = 0
	C6 = *(*int32)(unsafe.Add(a, _consts[55]))
	C7 = *(*int32)(unsafe.Add(a, _consts[148]))
	C8 = *(*int32)(unsafe.Add(a, uint32(C6+C7+bK*24)+8))
	iK = C8 + 8
	iL = 0
	cJ = bg
	bM = bK
	cK = C4
	goto cD
en:
	Fn2501(m, 42, 67560)
	a = m.M
	DR = m.ExcPending
	if DR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fw
	goto ar
cF:
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(aj+-1))))
	if Df&4 == 0 {
		E = r
		goto k
	}
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if fv == 5 {
		E = r
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = fv
	Dg = *(*int32)(unsafe.Add(a, uint32(aj+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(Dg)
	goto cH
cG:
	if aB&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aB)), float64(2.251799813685248e+15))
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aB))
	goto ar
D:
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = pK
	Fn2612(m, b+9120, b+5936, 67016, 1471976)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = cf
	pL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = pO
	Fn1682(m, b+9120, b+5920, b+5904, b+5888)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ch
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = pP
	if 1 < uint64(ch+-1) {
		goto eo
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	kO = float64(0)
	if base.F64_gt(kN, kO)|base.F64_lt(kN, kO) == 1 {
		goto aX
	}
	E = r
	goto k
cJ:
	if fx == 0 {
		E = r
		goto k
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = pG
	Dk = Fn2487(m, b+5952)
	a = m.M
	if Dk == 0 {
		E = r
		goto k
	}
	goto D
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cN == 72 {
		goto ep
	}
	if cN != 7 {
		goto eq
	}
	JX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cJ != base.I32_trunc_sat_f64_u(JX) {
		goto r
	}
	Do = int32(*(*uint16)(unsafe.Add(a, uint32(iM)+6)))
	if bM != Do {
		goto r
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(aj+-5)))
	JY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if Dp != base.I32_trunc_sat_f64_u(JY) {
		goto r
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if Dq != Dr {
		goto r
	}
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(aj+-1))))
	if Ds&1 != 0 {
		goto r
	}
	pS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = pT
	Dt = m.G0
	u = Dt - 48
	m.G0 = u
	iN = *(*int32)(unsafe.Add(a, _consts[55]))
	JZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[426])))
	iO = iN + base.I32_trunc_sat_f64_u(JZ)
	Du = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	cO = iN + Du
	Dv = int32(*(*uint16)(unsafe.Add(a, uint32(iO)+6)))
	if Dv != 0 {
		goto er
	}
	iP = cO + ak*20
	kP = *(*float64)(unsafe.Add(a, uint32(iP)+8))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(iP)+17)))
	if a6 != 58 {
		goto es
	}
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = a6
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = kP
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = a6
	fy = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = fy
	*(*int64)(unsafe.Add(a, uint32(u))) = fy
	Fn2591(m, u+32, u)
	a = m.M
	pU = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = pV
aY:
	m.G0 = u + 48
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = pY
et:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = a7
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = qr
	if a7 == 0 {
		E = r
		goto k
	}
	if a7 != 7 {
		goto eu
	}
	J2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.I32_trunc_sat_f64_u(J2) == 0 {
		E = r
		goto k
	}
eu:
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = qt
	DD = Fn2593(m, b+5728, 94352, 8)
	a = m.M
	if DD == 0 {
		goto ev
	}
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qu
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ci
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = qw
	if 1 < uint64(ci+-1) {
		goto ew
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	kR = float64(0)
	if base.F64_gt(kQ, kR)|base.F64_lt(kQ, kR) == 1 {
		goto aZ
	}
az:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = cj
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = qH
	if 1 < uint64(cj+-1) {
		goto ex
	}
	kS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	kT = float64(0)
	if base.F64_gt(kS, kT)|base.F64_lt(kS, kT) == 1 {
		goto a0
	}
aA:
	DM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if DM == 0 {
		goto en
	}
	qK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = qN
	Fn1531(m, b+9664, b+5648, 94352, b+5632, 1202696, 1)
	a = m.M
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	E = r
	goto k
eo:
	if ch == 0 {
		E = r
		goto k
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = pR
	Dn = Fn2487(m, b+5872)
	a = m.M
	if Dn == 0 {
		E = r
		goto k
	}
	goto aX
H:
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = qq
	goto et
I:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = fA
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = qj
	if base.I32_wrap_i64(fA) != 0 {
		goto ey
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = base.F64_convert_i32_u(iS)
	fB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = fB
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = qk
	Fn1583(m, b+9120, b+5824, aS)
	a = m.M
	DC = m.ExcPending
	if DC != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = qm
ey:
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qo
	goto H
aB:
	fz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fz
	goto I
r:
	qd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = qg
	Fn1683(m, b+9120, b+5792, b+5776)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qi
	goto H
eq:
	if cN&-129 != 67 {
		goto r
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if p6 != 1 {
		goto r
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = qa
	Fn1086(m, b+9120, b+5760, b+5744)
	a = m.M
	DA = m.ExcPending
	if DA != 0 {
		goto a
	}
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qc
	goto H
ep:
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if pZ != 1 {
		goto r
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if base.F64_gt(br, float64(-1)) == 0 {
		goto a1
	}
	if base.F64_lt(br, float64(4.294967296e+09)) == 0 {
		goto a1
	}
	aS = base.I32_trunc_sat_f64_u(br)
ez:
	if 2147483646 < uint32(aS) {
		goto a2
	}
	if base.F64_ne(br, base.F64_convert_i32_u(aS)) != 0 {
		goto a2
	}
	J1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	iS = base.I32_trunc_sat_f64_u(J1)
	cP = c + iS
	Dw = *(*int32)(unsafe.Add(a, uint32(cP)))
	if uint32(Dw) <= uint32(aS) {
		goto aB
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if uint32(Dx) <= uint32(aS) {
		goto aB
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(c+Dy+aS<<3)))
	if aC == 0 {
		goto aB
	}
	if 18444492273895866367 < uint64(aC) {
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aC
	goto I
er:
	iQ = ak << 3
	pW = int64(*(*uint8)(unsafe.Add(a, uint32(cO+ak+iQ&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = pW
	J0 = *(*float64)(unsafe.Add(a, uint32(cO+iQ+ak&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = J0
	goto aY
es:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = kP
	goto aY
a1:
	if base.F64_gt(br, float64(0)) != 0 {
		goto eB
	}
	iR = 0
eC:
	aS = iR
	goto ez
eB:
	iR = -1
	goto eC
a2:
	p0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = p3
	Fn1683(m, b+9120, b+5856, b+5840)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = p5
	goto H
eA:
	if aC&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aC))
	goto I
ev:
	if r == 6 {
		goto eD
	}
	DO = Fn2579(m, Db+701, l1)
	a = m.M
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(DO)
eD:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = P
	fG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = P
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = P
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = P
	Fn846(m, b+9120, b+5616, l1, b+5600, b+5584, b+5568, b+5552, b+5536, b+5520, b+5504, b+5488)
	a = m.M
	DQ = m.ExcPending
	if DQ != 0 {
		goto a
	}
	E = 6
	goto k
aZ:
	iT = base.I32_wrap_i64(a7)
	if iT != 33 {
		goto eE
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = qA
	DF = 0
	DG = m.G0
	e = DG - 48
	m.G0 = e
	iU = *(*int32)(unsafe.Add(a, _consts[55]))
	J3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[477])))
	cQ = iU + base.I32_trunc_sat_f64_u(J3)
	DH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if DH == DF {
		goto eF
	}
	DI = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if DI != 0 {
		goto eG
	}
eF:
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fC
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fC
J:
	fE = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fE
	qB = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = qB
	iV = base.I32_wrap_i64(fE)
	if iV == 33 {
		goto eH
	}
	if iV != 6 {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = 4665034322607079424
a3:
	m.G0 = e + 48
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = qF
	DK = Fn2593(m, b+5680, 7560, 8)
	a = m.M
	iW = base.B2i32(DK == 0)
eJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_convert_i32_u(iW)
	fF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = fF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qG
	goto az
ew:
	if ci == 0 {
		goto az
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = qy
	DE = Fn2487(m, b+5712)
	a = m.M
	if DE == 0 {
		goto az
	}
	goto aZ
eE:
	iW = base.B2i32(iT != 6)
	goto eJ
eG:
	DJ = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(iU+DJ)))
	if aD == 0 {
		fD = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = fD
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = fD
		goto J
	}
	if !(18444492273895866367 < uint64(aD)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aD
		goto J
	}
	if aD&4398046511104 != 0 {
		Fn2482(m, e+32, aD)
		a = m.M
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(aD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aD))
	goto J
eI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = 4665051914793123840
	goto a3
eH:
	qC = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = qD
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = 195
	J4 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(J4))
	goto a3
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 2
	if base.I32_wrap_i64(a7) != 5 {
		goto eK
	}
	kU = float64(0)
eL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = kU
	goto aA
ex:
	if cj == 0 {
		goto aA
	}
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = qJ
	DL = Fn2487(m, b+5664)
	a = m.M
	if DL == 0 {
		goto aA
	}
	goto a0
eK:
	kU = float64(1)
	goto eL
cs:
	D2 = int32(*(*uint16)(unsafe.Add(a, uint32(iZ))))
	D3 = 0
	D4 = *(*int32)(unsafe.Add(a, _consts[55]))
	D5 = *(*int32)(unsafe.Add(a, _consts[148]))
	D6 = *(*int32)(unsafe.Add(a, uint32(D4+D5+bN*24)+8))
	i1 = D6 + 8
	i2 = 0
	cR = bh
	bP = bN
	cS = D2
	goto ct
an:
	fO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fO
	goto ao
cw:
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(al+-1))))
	if Ed&4 == 0 {
		j = i
		goto f
	}
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	if fN == 5 {
		j = i
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = fN
	Ee = *(*int32)(unsafe.Add(a, uint32(al+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(Ee)
	goto cy
cx:
	if aE&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aE)), float64(2.251799813685248e+15))
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aE))
	goto ao
C:
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = rm
	Fn2612(m, b+9120, b+6976, 67016, 1471904)
	a = m.M
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = cl
	rn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = rq
	Fn1682(m, b+9120, b+6960, b+6944, b+6928)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cn
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = rr
	if 1 < uint64(cn+-1) {
		goto eM
	}
	kX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	kY = float64(0)
	if base.F64_gt(kX, kY)|base.F64_lt(kX, kY) == 1 {
		goto a4
	}
	j = i
	goto f
cA:
	if fP == 0 {
		j = i
		goto f
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = ri
	Ei = Fn2487(m, b+6992)
	a = m.M
	if Ei == 0 {
		j = i
		goto f
	}
	goto C
a4:
	cV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cV == 72 {
		goto eN
	}
	if cV != 7 {
		goto eO
	}
	J7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cR != base.I32_trunc_sat_f64_u(J7) {
		goto s
	}
	Em = int32(*(*uint16)(unsafe.Add(a, uint32(i3)+6)))
	if bP != Em {
		goto s
	}
	En = *(*int32)(unsafe.Add(a, uint32(al+-5)))
	J8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if En != base.I32_trunc_sat_f64_u(J8) {
		goto s
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if Eo != Ep {
		goto s
	}
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(al+-1))))
	if Eq&1 != 0 {
		goto s
	}
	ru = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = rv
	Er = m.G0
	v = Er - 48
	m.G0 = v
	i4 = *(*int32)(unsafe.Add(a, _consts[55]))
	J9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	i5 = i4 + base.I32_trunc_sat_f64_u(J9)
	Es = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	cW = i4 + Es
	Et = int32(*(*uint16)(unsafe.Add(a, uint32(i5)+6)))
	if Et != 0 {
		goto eP
	}
	i6 = cW + am*20
	kZ = *(*float64)(unsafe.Add(a, uint32(i6)+8))
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(i6)+17)))
	if a8 != 58 {
		goto eQ
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = a8
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = kZ
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = a8
	fQ = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = fQ
	*(*int64)(unsafe.Add(a, uint32(v))) = fQ
	Fn2591(m, v+32, v)
	a = m.M
	rw = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = rx
a5:
	m.G0 = v + 48
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = rA
eR:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = a9
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = r3
	if a9 == 0 {
		j = i
		goto f
	}
	Kc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	ja = base.I32_trunc_sat_f64_u(Kc)
	EB = base.B2i32(a9 != 7)
	if a9 != 7 {
		goto eS
	}
	if ja == 0 {
		j = i
		goto f
	}
eS:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if bi|128 != 195 {
		goto o
	}
	Kd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	Z = c + base.I32_trunc_sat_f64_u(Kd)
	EC = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch EC + -5 {
	case 0:
		goto eT
	default:
	case 3:
		goto eU
	case 7:
		goto eV
	case 18:
		goto eW
	}
o:
	if i == 6 {
		goto eX
	}
	EW = Fn2579(m, D9+701, l1)
	a = m.M
	EX = m.ExcPending
	if EX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(EW)
eX:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = Q
	f9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = Q
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = Q
	sn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = Q
	Fn846(m, b+9120, b+6480, l1, b+6464, b+6448, b+6432, b+6416, b+6400, b+6384, b+6368, b+6352)
	a = m.M
	EY = m.ExcPending
	if EY != 0 {
		goto a
	}
	j = 6
	goto f
eM:
	if cn == 0 {
		j = i
		goto f
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = rt
	El = Fn2487(m, b+6912)
	a = m.M
	if El == 0 {
		j = i
		goto f
	}
	goto a4
K:
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = r2
	goto eR
L:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = fS
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = rV
	if base.I32_wrap_i64(fS) != 0 {
		goto eY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = base.F64_convert_i32_u(i9)
	fT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = fT
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = rW
	Fn1583(m, b+9120, b+6864, aT)
	a = m.M
	EA = m.ExcPending
	if EA != 0 {
		goto a
	}
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = rY
eY:
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = r0
	goto K
aC:
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fR
	goto L
s:
	rP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = rS
	Fn1683(m, b+9120, b+6832, b+6816)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = rU
	goto K
eO:
	if cV&-129 != 67 {
		goto s
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if rI != 1 {
		goto s
	}
	rJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = rM
	Fn1086(m, b+9120, b+6800, b+6784)
	a = m.M
	Ey = m.ExcPending
	if Ey != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = rO
	goto K
eN:
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if rB != 1 {
		goto s
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if base.F64_gt(bs, float64(-1)) == 0 {
		goto a6
	}
	if base.F64_lt(bs, float64(4.294967296e+09)) == 0 {
		goto a6
	}
	aT = base.I32_trunc_sat_f64_u(bs)
eZ:
	if 2147483646 < uint32(aT) {
		goto a7
	}
	if base.F64_ne(bs, base.F64_convert_i32_u(aT)) != 0 {
		goto a7
	}
	Kb = *(*float64)(unsafe.Add(a, uint32(l4)))
	i9 = base.I32_trunc_sat_f64_u(Kb)
	cX = c + i9
	Eu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uint32(Eu) <= uint32(aT) {
		goto aC
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if uint32(Ev) <= uint32(aT) {
		goto aC
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aF = *(*int64)(unsafe.Add(a, uint32(c+Ew+aT<<3)))
	if aF == 0 {
		goto aC
	}
	if 18444492273895866367 < uint64(aF) {
		goto e0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aF
	goto L
eP:
	i7 = am << 3
	ry = int64(*(*uint8)(unsafe.Add(a, uint32(cW+am+i7&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = ry
	Ka = *(*float64)(unsafe.Add(a, uint32(cW+i7+am&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Ka
	goto a5
eQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = kZ
	goto a5
a6:
	if base.F64_gt(bs, float64(0)) != 0 {
		goto e1
	}
	i8 = 0
e2:
	aT = i8
	goto eZ
e1:
	i8 = -1
	goto e2
a7:
	rC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = rF
	Fn1683(m, b+9120, b+6896, b+6880)
	a = m.M
	Ex = m.ExcPending
	if Ex != 0 {
		goto a
	}
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = rH
	goto K
e0:
	if aF&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aF)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aF))
	goto L
eW:
	if bi != 195 {
		goto e3
	}
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	je = EM
e4:
	if je != 100 {
		goto o
	}
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = f0
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = sh
	f1 = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = f0
	EO = Fn2594(m, b+6768, b+6752)
	a = m.M
	if EO == 0 {
		goto o
	}
	if a9 != 7 {
		goto e5
	}
	if ja == 0 {
		j = i
		goto f
	}
e5:
	jf = 72
	jg = int32(*(*uint8)(unsafe.Add(a, _consts[379])))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg<<1)+uint32(_consts[51]))))
	cY = jg * 12
	bQ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[52])))
	EP = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[53])))
	if uint32(EP) <= uint32(bQ) {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[52]))) = bQ + jh
	EQ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*uint8)(unsafe.Add(a, uint32(EQ+int32(uint32(bQ)>>4)))) = uint8(jf)
	bj = bQ
e7:
	bR = c + bj
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bj + 16
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(bR))) = ji
	f2 = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = f2
	f3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = f2
	Fn2574(m, bj, ji, b+6736)
	a = m.M
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = ad
	f4 = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = f5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = base.F64_convert_i32_u(bj)
	f6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = f6
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = si
	Fn776(m, b+9120, b+6720, b+6704, b+6688, b+6672)
	a = m.M
	ET = m.ExcPending
	if ET != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = f8
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = F
	Fn984(m, b+7968, b+6656, b+6640, b+6624, b+6608)
	a = m.M
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = sk
	Fn2499(m, b+6592)
	a = m.M
	EV = m.ExcPending
	if EV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	if bi != 195 {
		goto e8
	}
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	jd = EJ
e9:
	if jd != 99 {
		goto o
	}
	fY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = fY
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = sd
	fZ = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = fY
	EL = Fn2594(m, b+6576, b+6560)
	a = m.M
	if EL == 0 {
		goto o
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = sf
	j = i
	goto f
eV:
	if bi != 195 {
		goto fa
	}
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	jc = EG
fb:
	if jc != 100 {
		goto o
	}
	fW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = fW
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = r9
	fX = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = fW
	EI = Fn2594(m, b+6544, b+6528)
	a = m.M
	if EI == 0 {
		goto o
	}
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = sb
	j = i
	goto f
eT:
	if bi != 195 {
		goto fc
	}
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	jb = ED
fd:
	if jb != 118 {
		goto o
	}
	fU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = fU
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = r5
	fV = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = fU
	EF = Fn2594(m, b+6512, b+6496)
	a = m.M
	if EF == 0 {
		goto o
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = r7
	j = i
	goto f
fc:
	EE = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	jb = EE
	goto fd
fa:
	EH = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	jc = EH
	goto fb
e8:
	EK = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	jd = EK
	goto e9
e3:
	EN = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	je = EN
	goto e4
e6:
	ER = Fn2503(m, jh, jf)
	a = m.M
	bj = ER
	goto e7
ce:
	Fa = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	Fb = 0
	Fc = *(*int32)(unsafe.Add(a, _consts[55]))
	Fd = *(*int32)(unsafe.Add(a, _consts[148]))
	Fe = *(*int32)(unsafe.Add(a, uint32(Fc+Fd+bS*24)+8))
	jn = Fe + 8
	jo = 0
	cZ = bk
	bU = bS
	c0 = Fa
	goto cf
ak:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = gh
	goto al
ci:
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if Fl&4 == 0 {
		s = l
		goto i
	}
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(an))))
	if gg == 5 {
		s = l
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = gg
	Fm = *(*int32)(unsafe.Add(a, uint32(an+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(Fm)
	goto ck
cj:
	if aG&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aG)), float64(2.251799813685248e+15))
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aG))
	goto al
B:
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = s3
	Fn2612(m, b+9120, b+5264, 67016, 1471832)
	a = m.M
	Fr = m.ExcPending
	if Fr != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = cp
	s4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = s7
	Fn1682(m, b+9120, b+5248, b+5232, b+5216)
	a = m.M
	Fs = m.ExcPending
	if Fs != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cr
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = s8
	if 1 < uint64(cr+-1) {
		goto fe
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	k3 = float64(0)
	if base.F64_gt(k2, k3)|base.F64_lt(k2, k3) == 1 {
		goto a8
	}
	s = l
	goto i
cm:
	if gi == 0 {
		s = l
		goto i
	}
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = sX
	Fq = Fn2487(m, b+5280)
	a = m.M
	if Fq == 0 {
		s = l
		goto i
	}
	goto B
a8:
	c3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c3 == 72 {
		goto ff
	}
	if c3 != 7 {
		goto fg
	}
	Kg = *(*float64)(unsafe.Add(a, uint32(l4)))
	if cZ != base.I32_trunc_sat_f64_u(Kg) {
		goto t
	}
	Fu = int32(*(*uint16)(unsafe.Add(a, uint32(jp)+6)))
	if bU != Fu {
		goto t
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(an+-5)))
	Kh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if Fv != base.I32_trunc_sat_f64_u(Kh) {
		goto t
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if Fw != Fx {
		goto t
	}
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if Fy&1 != 0 {
		goto t
	}
	tb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = tc
	Fz = m.G0
	w = Fz - 48
	m.G0 = w
	jq = *(*int32)(unsafe.Add(a, _consts[55]))
	Ki = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	jr = jq + base.I32_trunc_sat_f64_u(Ki)
	FA = *(*int32)(unsafe.Add(a, uint32(jr)+12))
	c4 = jq + FA
	FB = int32(*(*uint16)(unsafe.Add(a, uint32(jr)+6)))
	if FB != 0 {
		goto fh
	}
	js = c4 + ao*20
	k4 = *(*float64)(unsafe.Add(a, uint32(js)+8))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(js)+17)))
	if ba != 58 {
		goto fi
	}
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ba
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = k4
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = ba
	gj = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = gj
	*(*int64)(unsafe.Add(a, uint32(w))) = gj
	Fn2591(m, w+32, w)
	a = m.M
	td = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = te
a9:
	m.G0 = w + 48
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = th
fj:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = cs
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = tK
	if cs == 0 {
		s = l
		goto i
	}
	if cs != 7 {
		goto fk
	}
	Kl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.I32_trunc_sat_f64_u(Kl) == 0 {
		s = l
		goto i
	}
fk:
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = tM
	FJ = Fn2593(m, b+5056, 4392, 5)
	a = m.M
	if FJ != 0 {
		goto fl
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = tO
	FK = Fn2593(m, b+5040, 93024, 12)
	a = m.M
	if FK != 0 {
		goto fm
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = tQ
	FL = Fn2593(m, b+5024, 92168, 8)
	a = m.M
	if FL == 0 {
		goto fn
	}
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = tS
fn:
	if l == 6 {
		goto fo
	}
	FM = Fn2579(m, Fh+701, l1)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(FM)
fo:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = R
	gn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = R
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = tU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = R
	tV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = R
	Fn846(m, b+9120, b+5008, l1, b+4992, b+4976, b+4960, b+4944, b+4928, b+4912, b+4896, b+4880)
	a = m.M
	FO = m.ExcPending
	if FO != 0 {
		goto a
	}
	s = 6
	goto i
fe:
	if cr == 0 {
		s = l
		goto i
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = ta
	Ft = Fn2487(m, b+5200)
	a = m.M
	if Ft == 0 {
		s = l
		goto i
	}
	goto a8
M:
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = tJ
	goto fj
N:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = gl
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = tC
	if base.I32_wrap_i64(gl) != 0 {
		goto fp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = base.F64_convert_i32_u(jv)
	gm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = gm
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = tD
	Fn1583(m, b+9120, b+5152, aU)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto a
	}
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = tF
fp:
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = tH
	goto M
aD:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = gk
	goto N
t:
	tw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = tz
	Fn1683(m, b+9120, b+5120, b+5104)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = tB
	goto M
fg:
	if c3&-129 != 67 {
		goto t
	}
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if tp != 1 {
		goto t
	}
	tq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = tt
	Fn1086(m, b+9120, b+5088, b+5072)
	a = m.M
	FG = m.ExcPending
	if FG != 0 {
		goto a
	}
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = tv
	goto M
ff:
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if ti != 1 {
		goto t
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.F64_gt(bt, float64(-1)) == 0 {
		goto ba
	}
	if base.F64_lt(bt, float64(4.294967296e+09)) == 0 {
		goto ba
	}
	aU = base.I32_trunc_sat_f64_u(bt)
fq:
	if 2147483646 < uint32(aU) {
		goto bb
	}
	if base.F64_ne(bt, base.F64_convert_i32_u(aU)) != 0 {
		goto bb
	}
	Kk = *(*float64)(unsafe.Add(a, uint32(l4)))
	jv = base.I32_trunc_sat_f64_u(Kk)
	c5 = c + jv
	FC = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(FC) <= uint32(aU) {
		goto aD
	}
	FD = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if uint32(FD) <= uint32(aU) {
		goto aD
	}
	FE = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(c+FE+aU<<3)))
	if aH == 0 {
		goto aD
	}
	if 18444492273895866367 < uint64(aH) {
		goto fr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aH
	goto N
fh:
	jt = ao << 3
	tf = int64(*(*uint8)(unsafe.Add(a, uint32(c4+ao+jt&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = tf
	Kj = *(*float64)(unsafe.Add(a, uint32(c4+jt+ao&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Kj
	goto a9
fi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = k4
	goto a9
ba:
	if base.F64_gt(bt, float64(0)) != 0 {
		goto fs
	}
	ju = 0
ft:
	aU = ju
	goto fq
fs:
	ju = -1
	goto ft
bb:
	tj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = tm
	Fn1683(m, b+9120, b+5184, b+5168)
	a = m.M
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = to
	goto M
fr:
	if aH&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto N
fm:
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = t8
	s = l
	goto i
fl:
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = t6
	s = l
	goto i
cn:
	if base.B2i32(gp == 0) != 0 {
		c6 = 0
		goto aL
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = ug
	FP = Fn2487(m, b+4864)
	a = m.M
	c6 = FP
	goto aL
co:
	Fn2501(m, 42, 67560)
	a = m.M
	FW = m.ExcPending
	if FW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if gt != 0 {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 0
	goto c
cq:
	if base.B2i32(gr == 0) != 0 {
		c7 = 0
		goto aN
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = um
	FS = Fn2487(m, b+4816)
	a = m.M
	c7 = FS
	goto aN
fu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 2
	Kn = *(*float64)(unsafe.Add(a, uint32(l4)))
	jx = base.B2i32(gt != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Kn) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(jx)
	if jx != 1 {
		goto c
	}
	us = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ut
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(gu+-1) {
		goto fv
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	la = float64(0)
	c8 = base.F64_gt(k9, la) | base.F64_lt(k9, la)
bc:
	bA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_s(c8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = bA
	gv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = gv
	uw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ux = *(*int64)(unsafe.Add(a, uint32(l2)))
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = uy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bA
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = uw
	Fn156(m, b+9120, l1, b+4720, b+4704, b+4688, b+4672)
	a = m.M
	FV = m.ExcPending
	if FV != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = uC
	goto c
fv:
	if base.B2i32(gu == 0) != 0 {
		c8 = 0
		goto bc
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = uv
	FU = Fn2487(m, b+4736)
	a = m.M
	c8 = FU
	goto bc
b6:
	F7 = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	F8 = 0
	F9 = *(*int32)(unsafe.Add(a, _consts[55]))
	Ga = *(*int32)(unsafe.Add(a, _consts[148]))
	Gb = *(*int32)(unsafe.Add(a, uint32(F9+Ga+bV*24)+8))
	jB = Gb + 8
	jC = 0
	c9 = bl
	bX = bV
	da = F7
	goto b7
bd:
	jQ = 72
	jR = int32(*(*uint8)(unsafe.Add(a, _consts[379])))
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(jR<<1)+uint32(_consts[51]))))
	dg = jR * 12
	bY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[52])))
	G9 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[53])))
	if uint32(G9) <= uint32(bY) {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[52]))) = bY + jS
	Ha = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*uint8)(unsafe.Add(a, uint32(Ha+int32(uint32(bY)>>4)))) = uint8(jQ)
	a2 = bY
fx:
	bZ = c + a2
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = a2 + 16
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jT
	g7 = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = g7
	g8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g7
	Fn2574(m, a2, jT, b+1616)
	a = m.M
	Hc = m.ExcPending
	if Hc != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = wA
	Fn2575(m, a2, 1, b+1600)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 2
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = ae
	g9 = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = g9
	ha = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = ha
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = base.F64_convert_i32_u(a2)
	hb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hb
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = wB
	Fn776(m, b+9120, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	He = m.ExcPending
	if He != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = hd
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = G
	Fn984(m, b+8912, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	Hf = m.ExcPending
	if Hf != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = wD
	Fn2499(m, b+1456)
	a = m.M
	Hg = m.ExcPending
	if Hg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	db = c + jC
	jD = c + c9
	Gd = 0
	Ge = *(*int32)(unsafe.Add(a, _consts[59]))
	lc = float64(0)
	ap = jB + c + 9
	aq = Gd
	dc = c
	n = 0
	B = lc
	C = lc
fy:
	if bX != 65536 {
		goto fz
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(db)))
	if uint32(Gf) <= uint32(aq) {
		goto aE
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if uint32(Gg) <= uint32(aq) {
		goto aE
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(db)+4))
	aI = *(*int64)(unsafe.Add(a, uint32(dc+Gh)))
	if aI == 0 {
		goto aE
	}
	if 18444492273895866367 < uint64(aI) {
		goto fA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aI
aF:
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = uN
fB:
	Gk = int32(*(*uint16)(unsafe.Add(a, uint32(jD)+6)))
	if bX == Gk {
		goto O
	}
	if gD != 7 {
		goto fC
	}
	Gl = *(*int32)(unsafe.Add(a, _consts[151]))
	if Gl == Gc {
		goto O
	}
fC:
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = uR
	Fn1523(m, b+9088, b+1936, b+1920)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
	if 1 < uint64(gG+-1) {
		goto fD
	}
	ld = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[686])))
	le = float64(0)
	if base.F64_gt(ld, le)|base.F64_lt(ld, le) == 1 {
		goto O
	}
	o = n
	p = B
	q = C
j:
	jP = aq + 1
	if da != jP {
		ap = ap + 12
		aq = jP
		dc = dc + 8
		n = o
		B = p
		C = q
		goto fy
	}
	cu = o
	cb = p
	li = q
	goto b9
aE:
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = gF
	goto aF
fz:
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(ap+-1))))
	if Gi&4 == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gE == 5 {
		o = n
		p = B
		q = C
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = gE
	Gj = *(*int32)(unsafe.Add(a, uint32(ap+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(Gj)
	goto fB
fA:
	if aI&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	goto aF
O:
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = uZ
	Fn2612(m, b+9760, b+1888, 67016, 1471472)
	a = m.M
	Go = m.ExcPending
	if Go != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gI
	u0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = u1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = u0
	Fn1682(m, b+9808, b+1872, b+1856, b+1840)
	a = m.M
	Gp = m.ExcPending
	if Gp != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if 1 < uint64(gJ+-1) {
		goto fE
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	lg = float64(0)
	if base.F64_gt(lf, lg)|base.F64_lt(lf, lg) == 1 {
		goto be
	}
	o = n
	p = B
	q = C
	goto j
fD:
	if gG == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = uT
	Gn = Fn2487(m, b+1904)
	a = m.M
	if Gn == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	goto O
be:
	dd = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dd == 72 {
		goto fF
	}
	if dd != 7 {
		goto fG
	}
	Kq = *(*float64)(unsafe.Add(a, uint32(l4)))
	if c9 != base.I32_trunc_sat_f64_u(Kq) {
		goto u
	}
	Gr = int32(*(*uint16)(unsafe.Add(a, uint32(jD)+6)))
	if bX != Gr {
		goto u
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(ap+-5)))
	Kr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if Gs != base.I32_trunc_sat_f64_u(Kr) {
		goto u
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if Gt != Gu {
		goto u
	}
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(ap+-1))))
	if Gv&1 != 0 {
		goto u
	}
	u6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = u7
	Gw = m.G0
	x = Gw - 48
	m.G0 = x
	jE = *(*int32)(unsafe.Add(a, _consts[55]))
	Ks = *(*float64)(unsafe.Add(a, uint32(b+1760)))
	jF = jE + base.I32_trunc_sat_f64_u(Ks)
	Gx = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	de = jE + Gx
	Gy = int32(*(*uint16)(unsafe.Add(a, uint32(jF)+6)))
	if Gy != 0 {
		goto fH
	}
	jG = de + aq*20
	lh = *(*float64)(unsafe.Add(a, uint32(jG)+8))
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(jG)+17)))
	if bb != 58 {
		goto fI
	}
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bb
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = lh
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bb
	gK = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = gK
	*(*int64)(unsafe.Add(a, uint32(x))) = gK
	Fn2591(m, x+32, x)
	a = m.M
	u8 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = u9
bf:
	m.G0 = x + 48
fJ:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ct
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = vC
	if ct == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	if ct != 7 {
		goto fK
	}
	Kv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if base.I32_trunc_sat_f64_u(Kv) == 0 {
		o = n
		p = B
		q = C
		goto j
	}
fK:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if bm|128 != 195 {
		goto p
	}
	Kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	aa = c + base.I32_trunc_sat_f64_u(Kw)
	GH = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch GH + -3 {
	case 0:
		goto fL
	default:
	case 3:
		goto fM
	case 5:
		goto fN
	case 20:
		goto fO
	}
p:
	if n == 6 {
		goto fP
	}
	GU = Fn2579(m, Ge+701, l1)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(GU)
fP:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = S
	gW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = S
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = vM
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S
	vN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = vW
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	Fn846(m, b+9120, b+1376, l1, b+1360, b+1344, b+1328, b+1312, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	o = 6
	p = B
	q = C
	goto j
fE:
	if gJ == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = u5
	Gq = Fn2487(m, b+1824)
	a = m.M
	if Gq == 0 {
		o = n
		p = B
		q = C
		goto j
	}
	goto be
P:
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = vB
	goto fJ
u:
	vu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = vx
	Fn1683(m, b+9120, b+1744, b+1728)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = vz
	goto P
fG:
	if dd&-129 != 67 {
		goto u
	}
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if vn != 1 {
		goto u
	}
	vo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = vr
	Fn1086(m, b+9120, b+1712, b+1696)
	a = m.M
	GF = m.ExcPending
	if GF != 0 {
		goto a
	}
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = vt
	goto P
fF:
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if vb != 1 {
		goto u
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if base.F64_gt(bu, float64(-1)) == 0 {
		goto bg
	}
	if base.F64_lt(bu, float64(4.294967296e+09)) == 0 {
		goto bg
	}
	aV = base.I32_trunc_sat_f64_u(bu)
fQ:
	if 2147483646 < uint32(aV) {
		goto bh
	}
	if base.F64_ne(bu, base.F64_convert_i32_u(aV)) != 0 {
		goto bh
	}
	Ku = *(*float64)(unsafe.Add(a, uint32(l4)))
	jJ = base.I32_trunc_sat_f64_u(Ku)
	jK = *(*int32)(unsafe.Add(a, _consts[55]))
	df = jK + jJ
	Gz = *(*int32)(unsafe.Add(a, uint32(df)))
	if uint32(Gz) <= uint32(aV) {
		goto fR
	}
	GA = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if uint32(aV) < uint32(GA) {
		goto fS
	}
fR:
	gL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = gL
Q:
	GC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	if GC != 0 {
		goto fT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = base.F64_convert_i32_u(jJ)
	gN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gN
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = vc
	Fn1583(m, b+9120, b+1776, aV)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto a
	}
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ve
fT:
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = vg
	goto P
fH:
	jH = aq << 3
	va = int64(*(*uint8)(unsafe.Add(a, uint32(de+aq+jH&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = va
	Kt = *(*float64)(unsafe.Add(a, uint32(de+jH+aq&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Kt
	goto bf
fI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = lh
	goto bf
bg:
	if base.F64_gt(bu, float64(0)) != 0 {
		goto fU
	}
	jI = 0
fV:
	aV = jI
	goto fQ
fU:
	jI = -1
	goto fV
bh:
	vh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = vk
	Fn1683(m, b+9120, b+1808, b+1792)
	a = m.M
	GE = m.ExcPending
	if GE != 0 {
		goto a
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = vm
	goto P
fS:
	GB = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(jK+GB+aV<<3)))
	if aJ == 0 {
		gM = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = gM
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = gM
		goto Q
	}
	if !(18444492273895866367 < uint64(aJ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = aJ
		goto Q
	}
	if aJ&4398046511104 != 0 {
		Fn2482(m, b+9744, aJ)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = int64(uint64(aJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
	goto Q
fO:
	if bm != 195 {
		goto fW
	}
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	jO = GR
fX:
	if jO != 100 {
		goto p
	}
	gU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = gU
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = vK
	gV = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gU
	GT = Fn2594(m, b+1680, b+1664)
	a = m.M
	if GT != 0 {
		goto bd
	}
	goto p
fN:
	if bm != 195 {
		goto fY
	}
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	jN = GO
fZ:
	if jN != 99 {
		goto p
	}
	gS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = gS
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = vI
	gT = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gS
	GQ = Fn2594(m, b+1648, b+1632)
	a = m.M
	if GQ == 0 {
		goto p
	}
	goto bd
fM:
	if bm != 195 {
		goto f0
	}
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	jM = GL
f1:
	if jM != 115 {
		goto p
	}
	gQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = gQ
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = vG
	gR = 4681447832186519552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gQ
	GN = Fn2594(m, b+1440, b+1424)
	a = m.M
	if GN == 0 {
		goto p
	}
	o = n
	p = float64(1)
	q = C
	goto j
fL:
	if bm != 195 {
		goto f2
	}
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	jL = GI
f3:
	if jL != 115 {
		goto p
	}
	gO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = gO
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = vE
	gP = 4680800769593573376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gO
	GK = Fn2594(m, b+1408, b+1392)
	a = m.M
	if GK == 0 {
		goto p
	}
	o = n
	p = B
	q = float64(1)
	goto j
f2:
	GJ = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	jL = GJ
	goto f3
f0:
	GM = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	jM = GM
	goto f1
fY:
	GP = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	jN = GP
	goto fZ
fW:
	GS = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	jO = GS
	goto fX
ca:
	vX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = v2
	Fn2612(m, b+9120, b+1232, 97664, 1200824)
	a = m.M
	GX = m.ExcPending
	if GX != 0 {
		goto a
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = v4
	gY = 6
	if cu == gY {
		goto f4
	}
	GY = *(*int32)(unsafe.Add(a, _consts[59]))
	GZ = Fn2579(m, GY+701, l1)
	a = m.M
	G1 = m.ExcPending
	if G1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(GZ)
f4:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = T
	gZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = gZ
	g0 = 4681447832186519552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = g0
	g1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = T
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	v7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g0
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = we
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = T
	Fn846(m, b+9120, b+1216, l1, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
	g2 = gY
	goto cb
aK:
	wh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wm
	Fn2612(m, b+9120, b+1056, 88248, 1200896)
	a = m.M
	G4 = m.ExcPending
	if G4 != 0 {
		goto a
	}
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = wo
	if g2 == 6 {
		goto f5
	}
	G5 = *(*int32)(unsafe.Add(a, _consts[59]))
	G6 = Fn2579(m, G5+701, l1)
	a = m.M
	G7 = m.ExcPending
	if G7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(G6)
f5:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = U
	g4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = g4
	g5 = 4680800769593573376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = g5
	g6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = U
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = wq
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	wr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = wu
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g5
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = wy
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	Fn846(m, b+9120, b+1040, l1, b+1024, b+1008, b+992, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	G8 = m.ExcPending
	if G8 != 0 {
		goto a
	}
	goto c
cc:
	if g3 == 0 {
		goto c
	}
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = wg
	G3 = Fn2487(m, b+1072)
	a = m.M
	if G3 == 0 {
		goto c
	}
	goto aK
fw:
	Hb = Fn2503(m, jS, jQ)
	a = m.M
	a2 = Hb
	goto fx
bW:
	Hs = int32(*(*uint16)(unsafe.Add(a, uint32(jV))))
	Ht = 0
	Hu = *(*int32)(unsafe.Add(a, _consts[55]))
	Hv = *(*int32)(unsafe.Add(a, _consts[148]))
	Hw = *(*int32)(unsafe.Add(a, uint32(Hu+Hv+b0*24)+8))
	jX = Hw + 8
	jY = 0
	dh = bn
	b2 = b0
	di = Hs
	goto bX
bi:
	j7 = 72
	j8 = int32(*(*uint8)(unsafe.Add(a, _consts[379])))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(j8<<1)+uint32(_consts[51]))))
	do = j8 * 12
	b3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[52])))
	H6 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[53])))
	if uint32(H6) <= uint32(b3) {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[52]))) = b3 + j9
	H7 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*uint8)(unsafe.Add(a, uint32(H7+int32(uint32(b3)>>4)))) = uint8(j7)
	a3 = b3
f7:
	b4 = c + a3
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a3 + 16
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = ka
	hu = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = hu
	hv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hu
	Fn2574(m, a3, ka, b+2384)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	x2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = x3
	Fn2575(m, a3, 1, b+2368)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = 2
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = af
	hw = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = hw
	hx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = hx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = base.F64_convert_i32_u(a3)
	hy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hy
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = x4
	Fn776(m, b+9120, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = hA
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = I
	Fn984(m, b+7472, b+2288, b+2272, b+2256, b+2240)
	a = m.M
	Ic = m.ExcPending
	if Ic != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = x6
	Fn2499(m, b+2224)
	a = m.M
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hn
	goto ag
bZ:
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(ar+-1))))
	if HD&4 == 0 {
		L = H
		goto m
	}
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if hm == 5 {
		L = H
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = hm
	HE = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(HE)
	goto b1
b0:
	if aK&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto ag
A:
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = w2
	Fn2612(m, b+9648, b+2624, 67016, 1472048)
	a = m.M
	HJ = m.ExcPending
	if HJ != 0 {
		goto a
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = w8
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = w6
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = w5
	Fn1682(m, b+9120, b+2608, b+2592, b+2576)
	a = m.M
	HK = m.ExcPending
	if HK != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cv
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = w9
	if 1 < uint64(cv+-1) {
		goto f8
	}
	lo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	lp = float64(0)
	if base.F64_gt(lo, lp)|base.F64_lt(lo, lp) == 1 {
		goto bj
	}
	L = H
	goto m
b3:
	if ho == 0 {
		L = H
		goto m
	}
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = wY
	HI = Fn2487(m, b+2640)
	a = m.M
	if HI == 0 {
		L = H
		goto m
	}
	goto A
bj:
	dl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dl == 72 {
		goto f9
	}
	if dl != 7 {
		goto ga
	}
	Kz = *(*float64)(unsafe.Add(a, uint32(l4)))
	if dh != base.I32_trunc_sat_f64_u(Kz) {
		goto v
	}
	HM = int32(*(*uint16)(unsafe.Add(a, uint32(jZ)+6)))
	if b2 != HM {
		goto v
	}
	HN = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	KA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if HN != base.I32_trunc_sat_f64_u(KA) {
		goto v
	}
	HO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if HO != HP {
		goto v
	}
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+-1))))
	if HQ&1 != 0 {
		goto v
	}
	xc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = xd
	HR = m.G0
	y = HR - 48
	m.G0 = y
	j0 = *(*int32)(unsafe.Add(a, _consts[55]))
	KB = *(*float64)(unsafe.Add(a, uint32(b+2496)))
	j1 = j0 + base.I32_trunc_sat_f64_u(KB)
	HS = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	dm = j0 + HS
	HT = int32(*(*uint16)(unsafe.Add(a, uint32(j1)+6)))
	if HT != 0 {
		goto gb
	}
	j2 = dm + as*20
	lq = *(*float64)(unsafe.Add(a, uint32(j2)+8))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(j2)+17)))
	if bc != 58 {
		goto gc
	}
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bc
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = lq
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bc
	hp = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = hp
	*(*int64)(unsafe.Add(a, uint32(y))) = hp
	Fn2591(m, y+32, y)
	a = m.M
	xe = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = xf
bk:
	m.G0 = y + 48
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = xi
gd:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = cw
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = xL
	if cw == 0 {
		L = H
		goto m
	}
	if cw != 7 {
		goto ge
	}
	KE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.I32_trunc_sat_f64_u(KE) == 0 {
		L = H
		goto m
	}
ge:
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = xN
	H1 = Fn2593(m, b+2416, 69488, 8)
	a = m.M
	if H1 != 0 {
		goto bi
	}
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = xP
	H2 = Fn2593(m, b+2400, 92888, 23)
	a = m.M
	if H2 != 0 {
		goto bi
	}
	if H == 6 {
		goto gf
	}
	H3 = Fn2579(m, Hz+701, l1)
	a = m.M
	H4 = m.ExcPending
	if H4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(H3)
gf:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = V
	ht = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = V
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = xR
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = V
	xS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = V
	Fn846(m, b+9120, b+2208, l1, b+2192, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	L = 6
	goto m
f8:
	if cv == 0 {
		L = H
		goto m
	}
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = xb
	HL = Fn2487(m, b+2560)
	a = m.M
	if HL == 0 {
		L = H
		goto m
	}
	goto bj
R:
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = xK
	goto gd
S:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = hr
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = xD
	if base.I32_wrap_i64(hr) != 0 {
		goto gg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = base.F64_convert_i32_u(j5)
	hs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hs
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = xE
	Fn1583(m, b+9120, b+2512, aW)
	a = m.M
	H0 = m.ExcPending
	if H0 != 0 {
		goto a
	}
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = xG
gg:
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = xI
	goto R
aG:
	hq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hq
	goto S
v:
	xx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = xA
	Fn1683(m, b+9120, b+2480, b+2464)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = xC
	goto R
ga:
	if dl&-129 != 67 {
		goto v
	}
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if xq != 1 {
		goto v
	}
	xr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = xu
	Fn1086(m, b+9120, b+2448, b+2432)
	a = m.M
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = xw
	goto R
f9:
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if xj != 1 {
		goto v
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if base.F64_gt(bv, float64(-1)) == 0 {
		goto bl
	}
	if base.F64_lt(bv, float64(4.294967296e+09)) == 0 {
		goto bl
	}
	aW = base.I32_trunc_sat_f64_u(bv)
gh:
	if 2147483646 < uint32(aW) {
		goto bm
	}
	if base.F64_ne(bv, base.F64_convert_i32_u(aW)) != 0 {
		goto bm
	}
	KD = *(*float64)(unsafe.Add(a, uint32(l4)))
	j5 = base.I32_trunc_sat_f64_u(KD)
	dn = c + j5
	HU = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(HU) <= uint32(aW) {
		goto aG
	}
	HV = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if uint32(HV) <= uint32(aW) {
		goto aG
	}
	HW = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(c+HW+aW<<3)))
	if aL == 0 {
		goto aG
	}
	if 18444492273895866367 < uint64(aL) {
		goto gi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aL
	goto S
gb:
	j3 = as << 3
	xg = int64(*(*uint8)(unsafe.Add(a, uint32(dm+as+j3&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = xg
	KC = *(*float64)(unsafe.Add(a, uint32(dm+j3+as&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = KC
	goto bk
gc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = lq
	goto bk
bl:
	if base.F64_gt(bv, float64(0)) != 0 {
		goto gj
	}
	j4 = 0
gk:
	aW = j4
	goto gh
gj:
	j4 = -1
	goto gk
bm:
	xk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = xn
	Fn1683(m, b+9120, b+2544, b+2528)
	a = m.M
	HX = m.ExcPending
	if HX != 0 {
		goto a
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = xp
	goto R
gi:
	if aL&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto S
f6:
	H8 = Fn2503(m, j9, j7)
	a = m.M
	a3 = H8
	goto f7
bD:
	if hF == 0 {
		Ih = *(*int32)(unsafe.Add(a, _consts[55]))
		K = Ih
		goto g
	}
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ye
	Ii = 0
	kc = *(*int32)(unsafe.Add(a, _consts[55]))
	Ij = Fn2487(m, b+816)
	a = m.M
	if Ij == Ii {
		K = kc
		goto g
	}
	ab = kc
	goto bE
bF:
	Is = int32(*(*uint16)(unsafe.Add(a, uint32(ke))))
	It = 0
	Iu = *(*int32)(unsafe.Add(a, _consts[55]))
	Iv = *(*int32)(unsafe.Add(a, _consts[148]))
	Iw = *(*int32)(unsafe.Add(a, uint32(Iu+Iv+b5*24)+8))
	kg = Iw + 8
	kh = 0
	dp = bo
	b7 = b5
	dq = Is
	goto bG
Z:
	hJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hJ
	goto aa
bI:
	IB = int32(*(*uint8)(unsafe.Add(a, uint32(at+-1))))
	if IB&4 == 0 {
		goto n
	}
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(at))))
	if hI == 5 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = hI
	IC = *(*int32)(unsafe.Add(a, uint32(at+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(IC)
	goto bK
bJ:
	if aM&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto aa
y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	yu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = yv
	Fn2612(m, b+9120, b+720, 67016, 1472120)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hL
	yw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	yx = *(*int64)(unsafe.Add(a, uint32(l4)))
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = yz
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = yx
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = yw
	Fn1682(m, b+9120, b+704, b+688, b+672)
	a = m.M
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = bB
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = bB
	if 1 < uint64(bB+-1) {
		goto gl
	}
	lu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	lv = float64(0)
	if base.F64_gt(lu, lv)|base.F64_lt(lu, lv) == 1 {
		goto bn
	}
	goto n
bM:
	if hK == 0 {
		goto n
	}
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = yt
	IG = Fn2487(m, b+736)
	a = m.M
	if IG == 0 {
		goto n
	}
	goto y
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dt == 72 {
		goto gm
	}
	if dt != 7 {
		goto gn
	}
	KH = *(*float64)(unsafe.Add(a, uint32(l4)))
	if dp != base.I32_trunc_sat_f64_u(KH) {
		goto w
	}
	IK = int32(*(*uint16)(unsafe.Add(a, uint32(ki)+6)))
	if b7 != IK {
		goto w
	}
	IL = *(*int32)(unsafe.Add(a, uint32(at+-5)))
	if IL != base.I32_trunc_sat_f64_u(a4) {
		goto w
	}
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.I32_wrap_i64(cx) != IM {
		goto w
	}
	IN = int32(*(*uint8)(unsafe.Add(a, uint32(at+-1))))
	if IN&1 != 0 {
		goto w
	}
	yC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = yD
	IO = m.G0
	z = IO - 48
	m.G0 = z
	kj = *(*int32)(unsafe.Add(a, _consts[55]))
	KI = *(*float64)(unsafe.Add(a, uint32(b+592)))
	kk = kj + base.I32_trunc_sat_f64_u(KI)
	IP = *(*int32)(unsafe.Add(a, uint32(kk)+12))
	du = kj + IP
	IQ = int32(*(*uint16)(unsafe.Add(a, uint32(kk)+6)))
	if IQ != 0 {
		goto gp
	}
	kl = du + au*20
	lw = *(*float64)(unsafe.Add(a, uint32(kl)+8))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(kl)+17)))
	if bd != 58 {
		goto gq
	}
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bd
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = lw
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = bd
	hO = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = hO
	*(*int64)(unsafe.Add(a, uint32(z))) = hO
	Fn2591(m, z+32, z)
	a = m.M
	yE = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = yF
bo:
	m.G0 = z + 48
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = yI
gr:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = hS
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = y9
	if base.I32_wrap_i64(hS) != 0 {
		goto gs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 2
	KL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	kp = base.I32_trunc_sat_f64_u(KL)
	if kp != 0 {
		goto gt
	}
	lx = float64(0)
gu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = lx
	if kp == 0 {
		goto n
	}
gs:
	za = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = za
	zb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = zd
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = bC
	ze = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = zn
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	Fn847(m, b+9120, l1, b+512, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	IY = m.ExcPending
	if IY != 0 {
		goto a
	}
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = zp
	goto n
gl:
	if bB == 0 {
		goto n
	}
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = yB
	IJ = Fn2487(m, b+656)
	a = m.M
	if IJ == 0 {
		goto n
	}
	goto bn
T:
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = y8
	goto gr
U:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = hQ
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = y1
	if base.I32_wrap_i64(hQ) != 0 {
		goto gv
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = base.F64_convert_i32_u(ko)
	hR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hR
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y2
	Fn1583(m, b+9120, b+608, aX)
	a = m.M
	IX = m.ExcPending
	if IX != 0 {
		goto a
	}
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = y4
gv:
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = y6
	goto T
aH:
	hP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hP
	goto U
w:
	yV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = yY
	Fn1683(m, b+9120, b+576, b+560)
	a = m.M
	IW = m.ExcPending
	if IW != 0 {
		goto a
	}
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = y0
	goto T
gn:
	if dt&-129 != 67 {
		goto w
	}
	if cx != 1 {
		goto w
	}
	yP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = yS
	Fn1086(m, b+9120, b+544, b+528)
	a = m.M
	IV = m.ExcPending
	if IV != 0 {
		goto a
	}
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = yU
	goto T
gm:
	if cx != 1 {
		goto w
	}
	if base.F64_gt(a4, float64(-1)) == 0 {
		goto bp
	}
	if base.F64_lt(a4, float64(4.294967296e+09)) == 0 {
		goto bp
	}
	aX = base.I32_trunc_sat_f64_u(a4)
gw:
	if 2147483646 < uint32(aX) {
		goto bq
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(aX)) != 0 {
		goto bq
	}
	KK = *(*float64)(unsafe.Add(a, uint32(l4)))
	ko = base.I32_trunc_sat_f64_u(KK)
	dv = ab + ko
	IR = *(*int32)(unsafe.Add(a, uint32(dv)))
	if uint32(IR) <= uint32(aX) {
		goto aH
	}
	IS = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if uint32(IS) <= uint32(aX) {
		goto aH
	}
	IT = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(ab+IT+aX<<3)))
	if aN == 0 {
		goto aH
	}
	if 18444492273895866367 < uint64(aN) {
		goto gx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aN
	goto U
gp:
	km = au << 3
	yG = int64(*(*uint8)(unsafe.Add(a, uint32(du+au+km&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = yG
	KJ = *(*float64)(unsafe.Add(a, uint32(du+km+au&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = KJ
	goto bo
gq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = lw
	goto bo
bp:
	if base.F64_gt(a4, float64(0)) != 0 {
		goto gy
	}
	kn = 0
gz:
	aX = kn
	goto gw
gy:
	kn = -1
	goto gz
bq:
	yJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = yM
	Fn1683(m, b+9120, b+640, b+624)
	a = m.M
	IU = m.ExcPending
	if IU != 0 {
		goto a
	}
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = yO
	goto T
gx:
	if aN&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto U
gt:
	lx = float64(1)
	goto gu
bN:
	I7 = int32(*(*uint16)(unsafe.Add(a, uint32(ks))))
	I8 = 0
	I9 = *(*int32)(unsafe.Add(a, _consts[55]))
	Ja = *(*int32)(unsafe.Add(a, _consts[148]))
	Jb = *(*int32)(unsafe.Add(a, uint32(I9+Ja+b8*24)+8))
	kt = Jb + 8
	dw = bp
	ca = b8
	dx = I7
	lz = dF
	goto bO
ac:
	hW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hW
	goto ad
bQ:
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(av+-1))))
	if Ji&4 == 0 {
		N = J
		goto l
	}
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(av))))
	if hV == 5 {
		N = J
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = hV
	Jj = *(*int32)(unsafe.Add(a, uint32(av+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(Jj)
	goto bS
bR:
	if aO&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto ad
z:
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = zI
	Fn2612(m, b+9120, b+336, 67016, 1472264)
	a = m.M
	Jo = m.ExcPending
	if Jo != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hY
	zJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	zK = *(*int64)(unsafe.Add(a, uint32(l4)))
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = zK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = zJ
	Fn1682(m, b+9120, b+320, b+304, b+288)
	a = m.M
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = bD
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = bD
	if 1 < uint64(bD+-1) {
		goto gA
	}
	lC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	lD = float64(0)
	if base.F64_gt(lC, lD)|base.F64_lt(lC, lD) == 1 {
		goto br
	}
	N = J
	goto l
bU:
	if hX == 0 {
		N = J
		goto l
	}
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = zE
	Jn = Fn2487(m, b+352)
	a = m.M
	if Jn == 0 {
		N = J
		goto l
	}
	goto z
br:
	dA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dA == 72 {
		goto gB
	}
	if dA != 7 {
		goto gC
	}
	KN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if dw != base.I32_trunc_sat_f64_u(KN) {
		goto x
	}
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32(ku)+6)))
	if ca != Jr {
		goto x
	}
	Js = *(*int32)(unsafe.Add(a, uint32(av+-5)))
	KO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if Js != base.I32_trunc_sat_f64_u(KO) {
		goto x
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if Jt != Ju {
		goto x
	}
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(av+-1))))
	if Jv&1 != 0 {
		goto x
	}
	zP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = zQ
	Jw = m.G0
	A = Jw - 48
	m.G0 = A
	kv = *(*int32)(unsafe.Add(a, _consts[55]))
	KP = *(*float64)(unsafe.Add(a, uint32(b+208)))
	kw = kv + base.I32_trunc_sat_f64_u(KP)
	Jx = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	dB = kv + Jx
	Jy = int32(*(*uint16)(unsafe.Add(a, uint32(kw)+6)))
	if Jy != 0 {
		goto gD
	}
	kx = dB + aw*20
	lE = *(*float64)(unsafe.Add(a, uint32(kx)+8))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(kx)+17)))
	if be != 58 {
		goto gE
	}
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = be
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = lE
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = be
	h1 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = h1
	*(*int64)(unsafe.Add(a, uint32(A))) = h1
	Fn2591(m, A+32, A)
	a = m.M
	zR = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = zS
bs:
	m.G0 = A + 48
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = zV
gF:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = cy
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Ao
	if cy != 0 {
		goto gG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = 0
	N = J
	goto l
gA:
	if bD == 0 {
		N = J
		goto l
	}
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = zO
	Jq = Fn2487(m, b+272)
	a = m.M
	if Jq == 0 {
		N = J
		goto l
	}
	goto br
V:
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = An
	goto gF
W:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = h3
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Ag
	if base.I32_wrap_i64(h3) != 0 {
		goto gH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = base.F64_convert_i32_u(kA)
	h4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h4
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ah
	Fn1583(m, b+9120, b+224, aY)
	a = m.M
	JF = m.ExcPending
	if JF != 0 {
		goto a
	}
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Aj
gH:
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Al
	goto V
aI:
	h2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = h2
	goto W
x:
	Aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Ad
	Fn1683(m, b+9120, b+192, b+176)
	a = m.M
	JE = m.ExcPending
	if JE != 0 {
		goto a
	}
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = Af
	goto V
gC:
	if dA&-129 != 67 {
		goto x
	}
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	if z3 != 1 {
		goto x
	}
	z4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z7
	Fn1086(m, b+9120, b+160, b+144)
	a = m.M
	JD = m.ExcPending
	if JD != 0 {
		goto a
	}
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = z9
	goto V
gB:
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	if zW != 1 {
		goto x
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.F64_gt(bw, float64(-1)) == 0 {
		goto bt
	}
	if base.F64_lt(bw, float64(4.294967296e+09)) == 0 {
		goto bt
	}
	aY = base.I32_trunc_sat_f64_u(bw)
gI:
	if 2147483646 < uint32(aY) {
		goto bu
	}
	if base.F64_ne(bw, base.F64_convert_i32_u(aY)) != 0 {
		goto bu
	}
	KR = *(*float64)(unsafe.Add(a, uint32(l4)))
	kA = base.I32_trunc_sat_f64_u(KR)
	dC = X + kA
	Jz = *(*int32)(unsafe.Add(a, uint32(dC)))
	if uint32(Jz) <= uint32(aY) {
		goto aI
	}
	JA = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if uint32(JA) <= uint32(aY) {
		goto aI
	}
	JB = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(X+JB+aY<<3)))
	if aP == 0 {
		goto aI
	}
	if 18444492273895866367 < uint64(aP) {
		goto gJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aP
	goto W
gD:
	ky = aw << 3
	zT = int64(*(*uint8)(unsafe.Add(a, uint32(dB+aw+ky&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = zT
	KQ = *(*float64)(unsafe.Add(a, uint32(dB+ky+aw&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = KQ
	goto bs
gE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = be
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = lE
	goto bs
bt:
	if base.F64_gt(bw, float64(0)) != 0 {
		goto gK
	}
	kz = 0
gL:
	aY = kz
	goto gI
gK:
	kz = -1
	goto gL
bu:
	zX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z0
	Fn1683(m, b+9120, b+256, b+240)
	a = m.M
	JC = m.ExcPending
	if JC != 0 {
		goto a
	}
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = z2
	goto V
gJ:
	if aP&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto W
gG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 2
	KS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	kB = base.B2i32(cy != 7) | base.B2i32(base.I32_trunc_sat_f64_u(KS) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_convert_i32_u(kB)
	if kB != 1 {
		N = J
		goto l
	}
	if J == 6 {
		goto gM
	}
	JG = Fn2579(m, Je+701, l1)
	a = m.M
	JH = m.ExcPending
	if JH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(JG)
gM:
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Aq
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = W
	h5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = As
	At = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = AA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h5
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn846(m, b+9120, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	JI = m.ExcPending
	if JI != 0 {
		goto a
	}
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = AC
	N = 6
	goto l
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, i, r, s, j, t, u, v, w, x, k, y, z, A int64
	var B, b, C, D, l, n, f, E, o, d, F, G, H, p, I, J int32
	var e, K, q float64
	g = 0
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 72 {
		goto d
	}
	q = base.F64_convert_i32_s(l2)
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn1121(m, l0, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
f:
	m.G0 = b + 144
	return
d:
	e = base.F64_convert_i32_s(l2)
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(K)
	f = l + n
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(e, base.F64_convert_i32_u(E)) == D {
		q = e
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(n)
	if -1 < l2 {
		d = l2
		goto g
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto h
	}
	o = 0
i:
	d = o
g:
	if 2147483646 < uint32(d) {
		goto c
	}
	if base.F64_ne(e, base.F64_convert_i32_u(d)) != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(d) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(d) < uint32(G) {
		goto k
	}
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
a:
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
h:
	o = -1
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = e
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn1121(m, b+112, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto l
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+H+d<<3)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		p = b + 96
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	return
}
