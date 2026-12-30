package p5

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p4"
	"unsafe"
)

func Fn158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, jb, b, dc, g, e, G, F, N, O, P, T, U, X, Y, Z int32
	var aa, ab, an, bQ, bR, bS, bT, bU, bV, dd, jc, jd, H, B, je, I int32
	var J, jf, K, L, jg, jh, ji, de, bW, S, df, dg, jj, jk, dh, bX int32
	var di, W, ae, ac, ad, af, jl, jm, jn, ao, ap, jo, jp, jq, aJ, aZ int32
	var a0, jr, bY, dj, bZ, dk, js, dl, dm, dn, jt, ju, do, b0, b1, a1 int32
	var dp, jv, jw, dq, jx, dr, jy, ds, dt, d, v, k, l, n, o, p int32
	var i, q, r, j, w, x, s, t, y, c, z, f, b2, du, jz, jA int32
	var jB, jC, jD, dv, dw, jE, jF, jG, jH, jI, jJ, jK, jL, dx, jM, dy int32
	var jN, jO, jP, jQ, jR, jS, jT, a2, aK, jU, aq, dz, dA, jV, a3, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, dB, dC, dD, b3, bf, j4, j5, j6, aL int32
	var bg, dE, j7, dF, j8, b4, dG, dH, j9, ka, dI, dJ, kb, dK, kc, b5 int32
	var dL, dM, kd, dN, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, bh, dO, dP, b6, bi, ky, kz, kA int32
	var aM, bj, dQ, kB, dR, kC, b7, dS, dT, kD, kE, dU, dV, kF, dW, kG int32
	var b8, dX, dY, kH, dZ, kI, kJ, a4, aN, kK, ar, d0, d1, kL, bk, kM int32
	var d2, d3, b9, bl, kN, kO, kP, aO, bm, d4, kQ, d5, kR, ca, d6, d7 int32
	var kS, kT, d8, d9, kU, ea, kV, cb, eb, ec, kW, ed, kX, kY, ee, ef int32
	var kZ, k0, eg, k1, k2, k3, k4, k5, k6, a5, aP, k7, as, eh, ei, k8 int32
	var bn, k9, la, a6, aQ, lb, at, ej, ek, lc, bo, ld, le, a7, aR, lf int32
	var au, el, em, lg, bp, lh, li, a8, aS, lj, av, en, eo, lk, bq, ll int32
	var lm, a9, aT, ln, aw, ep, eq, lo, br, lp, lq, lr, ls, lt, lu, lv int32
	var lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, er, es, cc, bs, lN, lO, lP, lQ, ba, lR, et, bt, eu, aE, ev int32
	var lS, lT, lU, ew, lV, lW, lX, lY, lZ, ex, ey, cd, bu, l4, l5, l6 int32
	var l7, bv, l8, l9, bw, ez, eA, eB, ax, ma, eC, mb, mc, ay, md, bb int32
	var ce, eD, cf, me, mf, mg, cg, ch, ci, mh, mi, eE, eF, mj, mk, ml int32
	var mm, eG, mn, eH, eI, cj, bx, mo, mp, mq, mr, by, ms, mt, bz, eJ int32
	var eK, eL, az, mu, eM, mv, mw, aA, mx, bc, ck, eN, cl, my, mz, mA int32
	var cm, cn, co, mB, mC, eO, eP, mD, eQ, eR, cp, bA, mE, mF, mG, bd int32
	var bB, eS, mH, eT, mI, cq, eU, eV, mJ, mK, eW, mL, mM, eX, aU, mN int32
	var mO, E, eY, cr, mP, mQ, mR, eZ, mS, mT, mU, mV, cs, ct, aF, V int32
	var mW, mX, mY, e0, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int32
	var nb, nc, Q, cu, e1, cv, be, nd, ne, nf, e2, ng, e3, e4, nh, ni int32
	var nj, nk, e5, nl, e6, e7, nm, nn, no, np, aB, aC, nq, e8, nr, e9 int32
	var fa, ns, nt, nu, nv, nw, nx, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, bC, cN, bD, cO, ny, nz, nA, nB int32
	var nC, nD, fb, fc, cP, fd, fe, nE, cQ, nF, nG, nH, nI, nJ, nK, nL int32
	var nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0 int32
	var ff, R, cR, n1, C, n2, n3, fg, aV, fh, cS, fi, fj, aW, fk, cT float64
	var fl, n4, n5, n6, n7, aX, n8, aG, fm, cU, fn, fo, u, h, fp, fq float64
	var fr, fs, ft, fu, fv, fw, fx, n9, fy, fz, oa, ob, oc, od, oe, of float64
	var ag, ah, fA, fB, fC, fD, fE, fF, fG, fH, og, ai, aj, oh, oi, oj float64
	var ok, ak, al, fI, cV, fJ, fK, ol, om, fL, fM, fN, fO, fP, fQ, on float64
	var oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD float64
	var oE, oF, oG, oH, oI, fR, oJ, cW, fS, fT, oK, fU, oL, oM, oN, oO float64
	var oP, oQ, oR, oS, am, oT, oU, fV, fW, oV, oW, aY, oX, fX, oY, cX float64
	var fY, fZ, oZ, o0, cY, cZ, o1, o2 float64
	var A, c0, f0, f1, f2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd int64
	var f3, pe, pf, pg, f4, ph, pi, pj, f5, f6, f7, pk, pl, pm, pn, f8 int64
	var po, f9, ga, gb, gc, gd, pp, pq, pr, ps, pt, pu, ge, gf, pv, pw int64
	var px, py, pz, pA, gg, pB, pC, pD, pE, pF, pG, gh, gi, pH, pI, gj int64
	var gk, gl, gm, pJ, pK, pL, pM, gn, pN, pO, pP, pQ, c1, pR, pS, pT int64
	var pU, pV, gp, gq, gr, aD, pW, pX, pY, pZ, p0, gs, p1, p2, p3, p4 int64
	var gt, p5, p6, p7, p8, gu, gv, p9, qa, c2, c3, bE, gw, qb, qc, qd int64
	var qe, qf, qg, qh, gx, gy, qi, qj, qk, ql, qm, qn, qo, qp, gz, gA int64
	var qq, qr, qs, qt, qu, qv, gB, gC, gD, gE, gF, bF, gG, qw, qx, gH int64
	var gI, gJ, gK, gL, bG, gM, gN, qy, qz, qA, qB, qC, qD, qE, bH, gO int64
	var qF, qG, gP, gQ, qH, qI, bI, gR, qJ, qK, qL, qM, gS, gT, c4, qN int64
	var qO, qP, gU, gV, qQ, qR, gW, gX, c5, qS, qT, qU, qV, qW, gY, gZ int64
	var qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int64
	var g0, g1, g2, g3, g4, bJ, g5, rd, re, g6, g7, g8, g9, ha, bK, hb int64
	var hc, rf, rg, rh, hd, he, bL, hf, ri, rj, rk, rl, rm, rn, ro, rp int64
	var rq, rr, rs, rt, ru, hg, hh, hi, hj, hk, bM, hl, rv, rw, hm, hn int64
	var ho, hp, hq, bN, hr, hs, rx, ry, rz, rA, rB, rC, rD, c6, rE, rF int64
	var rG, rH, rI, rJ, rK, rL, rM, c7, rN, rO, rP, ht, hu, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, hv, r0, r1, hw, r2, r3, r4, r5, hx int64
	var hy, c8, hz, hA, r6, r7, r8, r9, sa, sb, sc, hB, hC, sd, se, hD int64
	var hE, sf, sg, hF, sh, si, sj, sk, sl, sm, sn, hG, hH, so, sp, hI int64
	var hJ, sq, sr, hK, ss, st, su, sv, sw, sx, sy, hL, hM, sz, sA, hN int64
	var hO, sB, sC, hP, sD, sE, sF, sG, sH, sI, sJ, hQ, hR, sK, sL, hS int64
	var hT, sM, sN, hU, sO, sP, sQ, sR, sS, sT, sU, hV, hW, sV, sW, hX int64
	var hY, hZ, h0, sX, sY, h1, h2, sZ, s0, s1, s2, s3, s4, s5, s6, s7 int64
	var s8, s9, ta, h3, h4, tb, tc, td, te, tf, tg, th, ti, h5, h6, c9 int64
	var da, tj, tk, tl, tm, h7, h8, h9, ia, tn, to, tp, tq, tr, ts, tt int64
	var tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, ib, ic, id, ie, tF int64
	var tG, ig, ih, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, ii, ij, ik int64
	var il, tR, tS, tT, tU, tV, tW, tX, tY, tZ, db, t0, t1, bO, im, t2 int64
	var t3, t4, t5, t6, t7, t8, in, io, ip, iq, ir, is, it, iu, iv, t9 int64
	var ua, ub, uc, ud, iw, ix, ue, iy, uf, ug, uh, ui, uj, uk, ul, um int64
	var un, uo, up, iz, iA, iB, iC, uq, ur, iD, iE, us, ut, uu, uv, uw int64
	var iF, iG, ux, iH, uy, uz, uA, uB, uC, iI, iJ, iK, iL, iM, bP, iN int64
	var iO, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, iP, aH int64
	var iQ, iR, uQ, uR, uS, uT, uU, uV, uW, uX, uY, iS, iT, uZ, u0, iU int64
	var iV, aI, u1, u2, u3, u4, u5, u6, iW, u7, u8, iX, u9, va, vb, vc int64
	var vd, iY, iZ, i0, i1, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo int64
	var vp, i2, i3, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, i4, vB int64
	var vC, i5, vD, vE, i6, vF, vG, vH, vI, vJ, vK, i7, vL, vM, vN, vO int64
	var vP, vQ, i8, vR, vS, vT, vU, vV, vW, vX, i9, vY, vZ, v0, v1, v2 int64
	var v3, ja, v4, v5, v6 int64
	_, _, _, _, _ = js, ju, jv, lF, no
	D = 0
	ff = float64(0)
	jb = m.G0
	b = jb - 7312
	m.G0 = b
	dc = -1
	g = D
	e = D
	G = D
	F = D
	N = D
	O = D
	R = ff
	P = D
	T = D
	U = D
	X = D
	Y = D
	Z = D
	aa = D
	ab = D
	an = D
	bQ = D
	bR = D
	bS = D
	bT = D
	bU = D
	bV = D
	cR = ff
	dd = D
aw:
	if dc == 1 {
		d = G
		v = F
		k = N
		l = O
		u = R
		n = P
		o = T
		p = U
		i = X
		q = Y
		r = Z
		j = aa
		w = ab
		x = an
		s = bQ
		t = bR
		y = bS
		c = bT
		z = bU
		f = bV
		h = cR
		b2 = dd
		goto E
	}
	if 33030144 <= uint32(b+5120) {
		goto F
	}
	jc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(jc-(b+5120)) < 131073 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cR
	Fn936(m, b+5120)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
F:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = A
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	B = H + l1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))))
	if je != 1 {
		goto h
	}
	n1 = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	if base.F64_ne(n1, float64(1)) != 0 {
		goto h
	}
	I = B + 4704
	J = B + 4696
	jf = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))) = uint8(jf)
	*(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))) = 0
	c0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c0
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = C
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(B)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f0
	n2 = *(*float64)(unsafe.Add(a, uint32(B)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = C
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f1
	n3 = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = n3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = C
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[95]))))
	fg = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f2
	K = b + 5064
	L = b + 5096
	if f1 != 9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = o4
	Fn1132(m, b+5104, b+2920)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
ay:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if o9 != 1 {
		goto az
	}
	de = b + 5104
aA:
	aV = *(*float64)(unsafe.Add(a, uint32(de)))
	if base.F64_lt(base.F64_abs(aV), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	S = an
	df = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
aC:
	dg = df & 13878
	if dg != 0 {
		goto aD
	}
	fj = float64(0)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = pd
	Fn2647(m, b+4496, b+2888, 88032, 1144016)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = f3
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pe
	if f3 != 1 {
		goto aF
	}
	dh = b + 5104
aG:
	aW = *(*float64)(unsafe.Add(a, uint32(dh)))
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	di = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
	W = ab
aI:
	if di&13878|dg == 0 {
		cw = g
		cx = e
		cy = G
		cz = F
		cA = N
		cB = O
		cY = R
		cC = P
		cD = T
		cE = U
		cF = X
		cG = Y
		cH = Z
		cI = aa
		cJ = W
		cK = S
		cL = K
		cM = L
		bC = I
		cN = B
		bD = J
		cO = H
		cZ = C
		i9 = f0
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = C
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(B)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f4
	n4 = *(*float64)(unsafe.Add(a, uint32(B)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	ae = b + 5016
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	ac = B + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	ad = B + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	af = b + 5032
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f4
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ph
	Fn2647(m, b+4992, b+2856, 67872, 1144088)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = C
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pj
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(ac))))
	n5 = *(*float64)(unsafe.Add(a, uint32(ad)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f5
	if f5 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	Fn2536(m, 42, 67584)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	nD = int32(m.ExcTag)
	v6 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if nD == 0 {
		goto aK
	}
	m.ExcPending = 1
aL:
	return
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v5
	Fn2534(m, b+40)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto d
h:
	nB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nB == 0 {
		goto aN
	}
	v2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v3
aO:
	m.G0 = b + 7312
	return
G:
	if base.I32_wrap_i64(i9) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cZ
	Fn2536(m, 42, 67584)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto d
E:
	if b2 != 0 {
		goto aQ
	}
	ge = 37
	*(*int64)(unsafe.Add(a, uint32(j))) = ge
	*(*int64)(unsafe.Add(a, uint32(i))) = ge
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = gf
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = gf
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = uint8(du)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = pA
	Fn670(m, b+4368, l1, b+2744, b+2728, b+2712)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	fp = *(*float64)(unsafe.Add(a, uint32(c)+3928))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fp
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = gg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fp
	*(*int64)(unsafe.Add(a, uint32(s))) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = pC
	Fn2647(m, b+5024, b+2696, 72712, 1226240)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = pE
	Fn146(m, b+4944, b, b+2680)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = pG
	Fn2647(m, b+4352, b+2664, 98640, 1226312)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = pI
	Fn2647(m, b+4336, b+2648, 98656, 1226384)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gj
	fq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if gm != 1 {
		goto aR
	}
	if gl != 1 {
		goto e
	}
	if base.F64_ne(fq, fr) != 0 {
		goto e
	}
	Q = g
c:
	i5 = 37
	*(*int64)(unsafe.Add(a, uint32(j))) = i5
	*(*int64)(unsafe.Add(a, uint32(i))) = i5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3904)))
	cX = *(*float64)(unsafe.Add(a, uint32(c)+3896))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = base.I64_extend_i32_u(cu) & 255
	if 1 < uint32((cu+-1)&255) {
		goto aS
	}
	fY = float64(0)
	cv = base.F64_gt(cX, fY) | base.F64_lt(cX, fY)
	be = e
H:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	nd = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3920)) = uint8(nd)
	i6 = 37
	*(*int64)(unsafe.Add(a, uint32(j))) = i6
	*(*int64)(unsafe.Add(a, uint32(i))) = i6
	*(*int64)(unsafe.Add(a, uint32(c)+3896)) = 0
	fZ = base.F64_convert_i32_s(cv)
	*(*float64)(unsafe.Add(a, uint32(c)+3912)) = fZ
	ne = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3904)) = uint8(ne)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	nf = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[111]))
	if e2 == nf {
		goto I
	}
	if uint32(l1) < uint32(e2) {
		goto aT
	}
	ng = *(*int32)(unsafe.Add(a, _consts[112]))
	e3 = int32(uint32(l1) >> 5)
	e4 = ng + e3&134217472 + e3&224
	vF = *(*int64)(unsafe.Add(a, uint32(e4)))
	vG = *(*int64)(unsafe.Add(a, uint32(e4)+16))
	if vF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(vG^-1) == 0 {
		goto I
	}
aT:
	nh = *(*int32)(unsafe.Add(a, _consts[113]))
	ni = 1
	*(*uint8)(unsafe.Add(a, uint32(nh+int32(uint32(l1)>>9)))) = uint8(ni)
I:
	nj = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3936)) = uint8(nj)
	*(*int64)(unsafe.Add(a, uint32(c)+3928)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	nk = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[111]))
	if e5 == nk {
		goto J
	}
	if uint32(l1) < uint32(e5) {
		goto aU
	}
	nl = *(*int32)(unsafe.Add(a, _consts[112]))
	e6 = int32(uint32(l1) >> 5)
	e7 = nl + e6&134217472 + e6&224
	vH = *(*int64)(unsafe.Add(a, uint32(e7)))
	vI = *(*int64)(unsafe.Add(a, uint32(e7)+16))
	if vH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(vI^-1) == 0 {
		goto J
	}
aU:
	nm = *(*int32)(unsafe.Add(a, _consts[113]))
	nn = 1
	*(*uint8)(unsafe.Add(a, uint32(nm+int32(uint32(l1)>>9)))) = uint8(nn)
J:
	no = 0
	np = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = np + -1
	aB = Q
	aC = be
aV:
	*(*int64)(unsafe.Add(a, uint32(j))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*float64)(unsafe.Add(a, uint32(n))) = u
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(k)
	if uint32(k&255) < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	nq = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[111]))
	if e8 == nq {
		goto i
	}
	if uint32(l1) < uint32(e8) {
		goto aW
	}
	nr = *(*int32)(unsafe.Add(a, _consts[112]))
	e9 = int32(uint32(l1) >> 5)
	fa = nr + e9&134217472 + e9&224
	vJ = *(*int64)(unsafe.Add(a, uint32(fa)))
	vK = *(*int64)(unsafe.Add(a, uint32(fa)+16))
	if vJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(vK^-1) == 0 {
		goto i
	}
aW:
	ns = *(*int32)(unsafe.Add(a, _consts[113]))
	nt = 1
	*(*uint8)(unsafe.Add(a, uint32(ns+int32(uint32(l1)>>9)))) = uint8(nt)
i:
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(d))) = i7
	oZ = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = oZ
	if i7 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	Fn2536(m, 42, 67584)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = o6
	Fn2647(m, b+4528, b+2936, 32888, 1143944)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = o8
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = pb
	Fn1034(m, b+4512, b+2904)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	de = b + 4512
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	if 9218868437227405311 < base.I64_reinterpret_f64(aV)&9223372036854775807 {
		bW = 0
		goto aY
	}
	fh = float64(4.294967296e+09)
	cS = base.F64_copysign(base.F64_sub(aV, base.F64_mul(base.F64_trunc(base.F64_mul(aV, float64(2.3283064365386963e-10))), fh)), aV)
	if base.F64_lt(cS, float64(0)) != 0 {
		goto aZ
	}
	fi = cS
a0:
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fi))
aY:
	S = bW
	df = bW
	goto aC
aZ:
	fi = base.F64_add(cS, fh)
	goto a0
aD:
	fj = float64(1)
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = pg
	Fn1034(m, b+4480, b+2872)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	dh = b + 4480
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		bX = 0
		goto a1
	}
	fk = float64(4.294967296e+09)
	cT = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), fk)), aW)
	if base.F64_lt(cT, float64(0)) != 0 {
		goto a2
	}
	fl = cT
a3:
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fl))
a1:
	di = bX
	W = bX
	goto aI
a2:
	fl = base.F64_add(cT, fk)
	goto a3
aJ:
	f6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = f6
	f7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = f6
	Fn1564(m, b+4464, b+2840, 67872, b+2824, 1144160, 1)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = C
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(B)+672)))
	n6 = *(*float64)(unsafe.Add(a, uint32(B)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	ao = B + 672
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	ap = B + 664
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f8
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = po
	Fn2647(m, b+4432, b+2808, 72440, 1144232)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f9
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(ao))))
	n7 = *(*float64)(unsafe.Add(a, uint32(ap)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gb
	if gb != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	Fn2536(m, 42, 67584)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto d
a4:
	gc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = gc
	gd = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gc
	Fn1564(m, b+4416, b+2792, 72440, b+2776, 1144304, 1)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = C
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2544)))
	aX = *(*float64)(unsafe.Add(a, uint32(B)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.I64_extend_i32_u(aJ)
	aZ = B + 2544
	a0 = B + 2536
	if aJ == 1 {
		aG = aX
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = pu
	Fn1034(m, b+4384, b+2760)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	aG = n8
a5:
	if base.F64_lt(base.F64_abs(aG), float64(9.223372036854776e+18)) == 0 {
		goto a6
	}
	dj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
	bZ = F
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 1
	fo = base.F64_convert_i32_s(dj | 4)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fo
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(a0))) = fo
	js = 0
	dl = *(*int32)(unsafe.Add(a, _consts[114]))
	dm = dl + dk
	*(*int32)(unsafe.Add(a, _consts[114])) = dm
	dn = b + 5000
	jt = *(*int32)(unsafe.Add(a, _consts[128]))
	if dl < jt {
		dr = dm
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	ju = 0
	do = *(*int32)(unsafe.Add(a, _consts[114]))
	b0 = *(*int32)(unsafe.Add(a, _consts[128]))
	if do <= b0 {
		dp = b0
		goto a8
	}
	b1 = b0
a9:
	if b1 != 0 {
		goto ba
	}
	a1 = 8
bb:
	if a1 < do {
		b1 = a1
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = a1
	dp = a1
a8:
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[129]))
	dq = Fn932(m, jw, dp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[129])) = dq
	if dq != 0 {
		goto bc
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	if 9218868437227405311 < base.I64_reinterpret_f64(aG)&9223372036854775807 {
		bY = 0
		goto bd
	}
	fm = float64(4.294967296e+09)
	cU = base.F64_copysign(base.F64_sub(aG, base.F64_mul(base.F64_trunc(base.F64_mul(aG, float64(2.3283064365386963e-10))), fm)), aG)
	if base.F64_lt(cU, float64(0)) != 0 {
		goto be
	}
	fn = cU
bf:
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fn))
bd:
	dj = bY
	bZ = bY
	goto a7
be:
	fn = base.F64_add(cU, fm)
	goto bf
K:
	jy = *(*int32)(unsafe.Add(a, _consts[129]))
	ds = jy + dr*164 + -164
	dt = b + 2956
	if dt == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	d = dn
	v = bZ
	k = aJ
	l = aZ
	u = aX
	n = a0
	o = ao
	p = ap
	i = ae
	q = ac
	r = ad
	j = af
	w = W
	x = S
	s = K
	t = L
	y = I
	c = B
	z = J
	f = H
	h = C
	b2 = 0
	goto E
bc:
	jx = *(*int32)(unsafe.Add(a, _consts[114]))
	dr = jx
	goto K
ba:
	a1 = b1 << 1
	goto bb
bg:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	er = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[131]))))
	cc = er * 12
	bs = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[132])))
	lN = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
	if uint32(lN) <= uint32(bs) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[132]))) = bs + es
	lO = *(*int32)(unsafe.Add(a, _consts[134]))
	lP = 72
	*(*uint8)(unsafe.Add(a, uint32(lO+int32(uint32(bs)>>4)))) = uint8(lP)
	ba = bs
bi:
	lR = 0
	et = *(*int32)(unsafe.Add(a, _consts[94]))
	bt = et + ba
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = lR
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 4
	eu = ba + 16
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	base.MemoryFill(m, et+eu, int32(0), int32(32))
	aE = f + ba
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 72
	fR = base.F64_convert_i32_u(ba)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = fR
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = tY
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	tZ = *(*int64)(unsafe.Add(a, uint32(d)))
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	db = tZ
	cW = oJ
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t1
	Fn2647(m, b+3440, b+680, 91776, 1230200)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bO
	im = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bO
	if 1 < uint64(bO+-1) {
		goto bj
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	fT = float64(0)
	if base.F64_gt(fS, fT)|base.F64_lt(fS, fT) == 1 {
		goto M
	}
N:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cW
	*(*int64)(unsafe.Add(a, uint32(d))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = uL
	Fn2647(m, b+3216, b+392, 89584, 1230776)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	uM = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = uN
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if eX != 33 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = uP
	aU = b + 3200
	mN = 0
	mO = m.G0
	E = mO - 48
	m.G0 = E
	eY = *(*int32)(unsafe.Add(a, _consts[94]))
	oT = *(*float64)(unsafe.Add(a, uint32(b+376)))
	cr = eY + base.I32_trunc_sat_f64_u(oT)
	mP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if mP == mN {
		goto bl
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if mQ != 0 {
		goto bm
	}
bl:
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = iP
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = iP
f:
	iR = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = iR
	uQ = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = uQ
	eZ = base.I32_wrap_i64(iR)
	if eZ == 33 {
		goto bn
	}
	if eZ != 6 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aU))) = 4665131079630323712
O:
	m.G0 = E + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uT = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = uU
	mS = Fn2628(m, b+360, 7648, 8)
	a = m.M
	fW = base.F64_convert_i32_s(mS)
bp:
	*(*int64)(unsafe.Add(a, uint32(i))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = fW
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uW
	oV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if base.F64_eq(oV, float64(0)) != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uY
	Fn2647(m, b+3184, b+344, 89584, 1230848)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iT
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u0
	Fn1726(m, b+3168, b+328, b+312)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
bq:
	iU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = iU
	iV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = iV
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	mV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(oW, base.F64_convert_i32_u(mV)) == 0 {
		Q = g
		goto c
	}
	cs = g
	aY = float64(0)
br:
	if base.F64_gt(aY, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(aY, float64(4.294967296e+09)) == 0 {
		goto P
	}
	aF = base.I32_trunc_sat_f64_u(aY)
	V = cs
bs:
	if 2147483646 < uint32(aF) {
		goto Q
	}
	if base.F64_ne(aY, base.F64_convert_i32_u(aF)) != 0 {
		goto Q
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(mW) <= uint32(aF) {
		goto j
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(mX) <= uint32(aF) {
		goto j
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aI = *(*int64)(unsafe.Add(a, uint32(f+mY+aF<<3)))
	if aI == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(aI) {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aI
k:
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u8
	m0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if m0 != 0 {
		goto bu
	}
	iX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iX
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iX
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u9
	Fn1616(m, b+3136, b+264, aF)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	va = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = vb
bu:
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = vd
bv:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iZ
	Fn2647(m, b+3088, b+248, 91488, 1230920)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = i0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vf
	Fn2647(m, b+3072, b+232, 98936, 1230992)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	vg = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vh
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if m4 != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	Fn2536(m, 42, 67584)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto d
R:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ic
	Fn2647(m, b+3504, b+1176, 98888, 1229912)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = id
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = tG
	Fn2647(m, b+3488, b+1160, 98744, 1229984)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = tI
	Fn2647(m, b+4656, b+1144, 98752, 1230056)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = tQ
	Fn1722(m, b+3472, b+1128, b+1112, b+1096, b+1080)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ii
	Fn2647(m, b+4624, b+1064, 98872, 1230128)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = il
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = il
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = tU
	Fn1715(m, b+3456, b+1048, b+1032, b+1016)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	tV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = tW
	goto b
aQ:
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = lG + -1
	tD = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = tD
	tE = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = tE
	aB = g
	aC = e
	goto aV
e:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if 1 < uint64(gn+-1) {
		goto bx
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	ft = float64(0)
	if base.F64_gt(fs, ft)|base.F64_lt(fs, ft) == 1 {
		goto S
	}
	Q = g
	goto c
aR:
	dv = base.I32_wrap_i64(gl)
	dw = base.I32_wrap_i64(gm)
	if dw&-129 != 67 {
		goto by
	}
	if dv&-129 == 67 {
		goto bz
	}
by:
	if dw != dv {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fq) != base.I32_trunc_sat_f64_u(fr) {
		goto e
	}
	Q = g
	goto c
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = pM
	jE = Fn2629(m, b+2632, b+2616)
	a = m.M
	if jE != 0 {
		Q = g
		goto c
	}
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = pQ
	Fn2647(m, b+4320, b+2584, 94840, 1226456)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c1
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = pR
	if 1 < uint64(c1+-1) {
		goto bA
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		goto T
	}
	Q = g
	goto c
bx:
	if gn == 0 {
		Q = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = pO
	jF = Fn2522(m, b+2600)
	a = m.M
	if jF == 0 {
		Q = g
		goto c
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = pV
	Fn2647(m, b+4304, b+2552, 94840, 1226960)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gq
	Fn2647(m, b+5008, b+2536, 97192, 1227032)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[142]))
	dx = Fn2516(m, jK, 6)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, _consts[94]))
	dy = dx + jM
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(dy))) = jL + 267
	gr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gr
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gr
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = pW
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aD
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = p0
	Fn145(m, b+4288, b+2520, l1, b+2504, b+2488, b+2472, b+2456)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	if 1 < uint64(gs+-1) {
		goto bB
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	fx = float64(0)
	if base.F64_gt(fw, fx)|base.F64_lt(fw, fx) == 1 {
		goto U
	}
	Q = g
	goto c
bA:
	if c1 == 0 {
		Q = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = pT
	jH = Fn2522(m, b+2568)
	a = m.M
	if jH == 0 {
		Q = g
		goto c
	}
	goto T
U:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if jP != 7 {
		goto bC
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if base.I32_trunc_sat_f64_u(n9) == 0 {
		goto b
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = p4
	Fn147(m, b+7176, b+2424)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if 1 < uint64(gt+-1) {
		goto bD
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	fz = float64(0)
	if base.F64_gt(fy, fz)|base.F64_lt(fy, fz) == 1 {
		goto V
	}
	goto b
bB:
	if gs == 0 {
		Q = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p2
	jO = Fn2522(m, b+2440)
	a = m.M
	if jO == 0 {
		Q = g
		goto c
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = p8
	Fn2647(m, b+4240, b+2392, 92736, 1227104)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qa
	Fn2647(m, b+4224, b+2376, 95464, 1227176)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c2
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c2
	a2 = b + 2360
	aK = b + 2344
	jU = m.G0
	aq = jU - 32
	m.G0 = aq
	gw = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if gw != 1 {
		goto bE
	}
	qb = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	oa = *(*float64)(unsafe.Add(a, uint32(a2)))
	ob = *(*float64)(unsafe.Add(a, uint32(aK)))
	a3 = base.B2i32(qb == 1) & base.F64_eq(oa, ob)
l:
	m.G0 = aq + 32
	*(*int64)(unsafe.Add(a, uint32(j))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_s(a3)
	if a3 == 0 {
		goto bF
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = qh
bF:
	gx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = gx
	gy = 4681293900558630912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gx
	Fn1123(m, b+4192, b+2328, b+2312)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if base.F64_eq(oe, float64(0)) != 0 {
		goto bG
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if jX != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	Fn2536(m, 42, 67584)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto d
bD:
	if gt == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p6
	jR = Fn2522(m, b+2408)
	a = m.M
	if jR == 0 {
		goto b
	}
	goto V
bE:
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dA = base.I32_wrap_i64(gw)
	if dA&-129 != 67 {
		goto bI
	}
	if dz&-129 == 67 {
		qc = *(*int64)(unsafe.Add(a, uint32(a2)+8))
		*(*int64)(unsafe.Add(a, uint32(aq)+24)) = qc
		qd = *(*int64)(unsafe.Add(a, uint32(a2)))
		*(*int64)(unsafe.Add(a, uint32(aq)+16)) = qd
		qe = *(*int64)(unsafe.Add(a, uint32(aK)))
		*(*int64)(unsafe.Add(a, uint32(aq))) = qe
		qf = *(*int64)(unsafe.Add(a, uint32(aK)+8))
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = qf
		jV = Fn2629(m, aq+16, aq)
		a = m.M
		a3 = jV
		goto l
	}
bI:
	if dA != dz {
		a3 = 0
		goto l
	}
	oc = *(*float64)(unsafe.Add(a, uint32(a2)))
	od = *(*float64)(unsafe.Add(a, uint32(aK)))
	a3 = base.B2i32(base.I32_trunc_sat_f64_u(oc) == base.I32_trunc_sat_f64_u(od))
	goto l
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qE
	Fn2647(m, b+4112, b+2296, 94840, 1227464)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bH
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bH
	if 1 < uint64(bH+-1) {
		goto bJ
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	fB = float64(0)
	if base.F64_gt(fA, fB)|base.F64_lt(fA, fB) != 1 {
		goto m
	}
W:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = bI
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bI
	if 1 < uint64(bI+-1) {
		goto bK
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	fD = float64(0)
	if base.F64_gt(fC, fD)|base.F64_lt(fC, fD) == 1 {
		goto X
	}
n:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c4
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qN
	if 1 < uint64(c4+-1) {
		goto bL
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	fF = float64(0)
	if base.F64_gt(fE, fF)|base.F64_lt(fE, fF) != 1 {
		goto o
	}
Y:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gX
	Fn2647(m, b+4016, b+2184, 95504, 1227608)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c5
	qS = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qS
	if 1 < uint64(c5+-1) {
		goto bM
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	fH = float64(0)
	if base.F64_gt(fG, fH)|base.F64_lt(fG, fH) == 1 {
		goto Z
	}
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qn
	Fn1564(m, b+4160, b+824, 95424, b+808, 1227248, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qp
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gz
	Fn2647(m, b+4144, b+792, 4392, 1227320)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = qr
	j1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if j1 != 72 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	j2 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(of))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(j2)
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	dC = 72
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[131]))))
	b3 = dB * 12
	bf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[132])))
	j4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[133])))
	if uint32(j4) <= uint32(bf) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[132]))) = bf + dD
	j5 = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(j5+int32(uint32(bf)>>4)))) = uint8(dC)
	aL = bf
bQ:
	bg = f + aL
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aL + 16
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qv
	dE = b + 760
	ag = *(*float64)(unsafe.Add(a, uint32(dE)))
	gB = *(*int64)(unsafe.Add(a, uint32(dE)+8))
	gC = gB + -1
	if 3 < uint64(gC) {
		goto p
	}
	switch base.I32_wrap_i64(gC) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bR
	}
	gD = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(gD) {
		goto bS
	}
	gE = gD
bT:
	bF = gE
aa:
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[94]))
	dI = ka + aL
	*(*int32)(unsafe.Add(a, uint32(dI))) = 1
	if bF == 0 {
		goto bU
	}
	gG = bF
bV:
	*(*int64)(unsafe.Add(a, uint32(dI+j9)+16)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qx
	dJ = b + 744
	ah = *(*float64)(unsafe.Add(a, uint32(dJ)))
	gH = *(*int64)(unsafe.Add(a, uint32(dJ)+8))
	gI = gH + -1
	if 3 < uint64(gI) {
		goto q
	}
	switch base.I32_wrap_i64(gI) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bW
	}
	gJ = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(gJ) {
		goto bX
	}
	gK = gJ
bY:
	bG = gK
ab:
	kd = *(*int32)(unsafe.Add(a, _consts[94]))
	dN = kd + aL
	*(*int32)(unsafe.Add(a, uint32(dN))) = 2
	if bG == 0 {
		goto bZ
	}
	gM = bG
b0:
	*(*int64)(unsafe.Add(a, uint32(dN+8)+16)) = gM
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	gN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = base.F64_convert_i32_u(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gN
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qy
	Fn1113(m, b+4832, b+728)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)))
	if kf != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	Fn2536(m, 42, 67584)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto d
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qt
	Fn1723(m, b+4848, b+776)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto bO
bP:
	j6 = Fn2538(m, dD, dC)
	a = m.M
	aL = j6
	goto bQ
p:
	bF = gB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto aa
bR:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto p
	}
b2:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	dH = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
b3:
	bF = base.I64_extend_i32_u(dH) | -2212217395085312
	goto aa
bS:
	gE = 9221120237041090560
	goto bT
ac:
	j7 = 0
	dF = Fn2516(m, j7, 4)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, _consts[94]))
	b4 = dF + j8
	gF = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(b4))) = base.F64_lt(ag, float64(0))
	if uint64(gF) < 4294967296 {
		goto b4
	}
	dG = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = dG
	dH = dF
	goto b3
b4:
	dG = 1
	goto b5
bU:
	gG = -2243003720663040
	goto bV
q:
	bG = gH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto ab
bW:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto q
	}
b6:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	dM = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
b7:
	bG = base.I64_extend_i32_u(dM) | -2212217395085312
	goto ab
bX:
	gK = 9221120237041090560
	goto bY
ad:
	kb = 0
	dK = Fn2516(m, kb, 4)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, _consts[94]))
	b5 = dK + kc
	gL = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(b5))) = base.F64_lt(ah, float64(0))
	if uint64(gL) < 4294967296 {
		goto b8
	}
	dL = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = dL
	dM = dK
	goto b7
b8:
	dL = 1
	goto b9
bZ:
	gM = -2243003720663040
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = qC
	Fn1564(m, b+4816, b+712, 95448, b+696, 1227392, 1)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto b
m:
	gP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gP
	gQ = 4680376907861065728
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gQ
	Fn1543(m, b+4096, b+2264, -1925467671)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qI
	goto W
bJ:
	if bH == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qG
	kj = Fn2522(m, b+2280)
	a = m.M
	if kj != 0 {
		goto W
	}
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = qM
	Fn2647(m, b+4064, b+2232, 94864, 1227536)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gS
	goto n
bK:
	if bI == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qK
	kl = Fn2522(m, b+2248)
	a = m.M
	if kl == 0 {
		goto n
	}
	goto X
o:
	gU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = gU
	gV = 4679407138605367296
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gV
	Fn1543(m, b+4048, b+2200, -199021106)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qR
	goto Y
bL:
	if c4 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = qP
	kn = Fn2522(m, b+2216)
	a = m.M
	if kn != 0 {
		goto Y
	}
	goto o
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = qW
	Fn2647(m, b+4000, b+2152, 95504, 1227680)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gZ
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = qY
	Fn1726(m, b+4768, b+2136, b+2120)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = q0
	Fn2647(m, b+3984, b+2104, 92896, 1227752)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q2
	ku = *(*int32)(unsafe.Add(a, uint32(i)))
	if ku != 72 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	kv = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(og))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(kv)
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = q8
	Fn2647(m, b+3952, b+2072, 92736, 1227824)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	dO = 72
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[131]))))
	b6 = bh * 12
	bi = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[132])))
	ky = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[133])))
	if uint32(ky) <= uint32(bi) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[132]))) = bi + dP
	kz = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(kz+int32(uint32(bi)>>4)))) = uint8(dO)
	aM = bi
cd:
	bj = f + aM
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aM + 16
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = rc
	dQ = b + 2056
	ai = *(*float64)(unsafe.Add(a, uint32(dQ)))
	g0 = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	g1 = g0 + -1
	if 3 < uint64(g1) {
		goto r
	}
	switch base.I32_wrap_i64(g1) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto ce
	}
	g2 = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(g2) {
		goto cf
	}
	g3 = g2
cg:
	bJ = g3
ae:
	kD = 0
	kE = *(*int32)(unsafe.Add(a, _consts[94]))
	dU = kE + aM
	*(*int32)(unsafe.Add(a, uint32(dU))) = 1
	if bJ == 0 {
		goto ch
	}
	g5 = bJ
ci:
	*(*int64)(unsafe.Add(a, uint32(dU+kD)+16)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = re
	dV = b + 2040
	aj = *(*float64)(unsafe.Add(a, uint32(dV)))
	g6 = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	g7 = g6 + -1
	if 3 < uint64(g7) {
		goto s
	}
	switch base.I32_wrap_i64(g7) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cj
	}
	g8 = base.I64_reinterpret_f64(aj)
	if 18444492273895866367 < uint64(g8) {
		goto ck
	}
	g9 = g8
cl:
	bK = g9
af:
	kH = *(*int32)(unsafe.Add(a, _consts[94]))
	dZ = kH + aM
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 2
	if bK == 0 {
		goto cm
	}
	hb = bK
cn:
	*(*int64)(unsafe.Add(a, uint32(dZ+8)+16)) = hb
	*(*int32)(unsafe.Add(a, uint32(bj))) = 2
	hc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = hc
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hc
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = rf
	Fn1113(m, b+4752, b+2024)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = rh
	Fn2647(m, b+3920, b+2008, 95464, 1227896)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = he
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hd
	a4 = b + 1992
	aN = b + 1976
	kK = m.G0
	ar = kK - 32
	m.G0 = ar
	hf = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if hf != 1 {
		goto co
	}
	ri = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	oh = *(*float64)(unsafe.Add(a, uint32(a4)))
	oi = *(*float64)(unsafe.Add(a, uint32(aN)))
	bk = base.B2i32(ri == 1) & base.F64_eq(oh, oi)
t:
	m.G0 = ar + 32
	if bk == 0 {
		goto cp
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ro
cq:
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = rB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = rD
	Fn2647(m, b+3840, b+1896, 98728, 1228040)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c6
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rE
	if 1 < uint64(c6+-1) {
		goto cr
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	cV = float64(0)
	ee = base.F64_gt(fI, cV) | base.F64_lt(fI, cV)
	if ee != 0 {
		goto cs
	}
	fJ = float64(1)
ct:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fJ
	if ee == 0 {
		goto u
	}
ag:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c7
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = rN
	if 1 < uint64(c7+-1) {
		goto cu
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	fM = float64(0)
	if base.F64_gt(fL, fM)|base.F64_lt(fL, fM) == 1 {
		goto ah
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rV
	Fn144(m, b+4720, b, b+1816, b+1800)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = rZ
	Fn144(m, b+4704, b, b+1784, b+1768)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	if 1 < uint64(hv+-1) {
		goto cv
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) == 1 {
		goto ai
	}
	goto b
bM:
	if c5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qU
	kq = Fn2522(m, b+2168)
	a = m.M
	if kq == 0 {
		goto b
	}
	goto Z
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = q4
	Fn1723(m, b+3968, b+2088)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q6
	goto cb
cc:
	kA = Fn2538(m, dP, dO)
	a = m.M
	aM = kA
	goto cd
r:
	bJ = g0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto ae
ce:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto cw
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto r
	}
cw:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	dT = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
cx:
	bJ = base.I64_extend_i32_u(dT) | -2212217395085312
	goto ae
cf:
	g3 = 9221120237041090560
	goto cg
aj:
	kB = 0
	dR = Fn2516(m, kB, 4)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, _consts[94]))
	b7 = dR + kC
	g4 = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = g4
	*(*int32)(unsafe.Add(a, uint32(b7))) = base.F64_lt(ai, float64(0))
	if uint64(g4) < 4294967296 {
		goto cy
	}
	dS = 2
cz:
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dS
	dT = dR
	goto cx
cy:
	dS = 1
	goto cz
ch:
	g5 = -2243003720663040
	goto ci
s:
	bK = g6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aj)) | -2251799813685248
	goto af
cj:
	if base.F64_ge(aj, float64(0)) == 0 {
		goto cA
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		goto s
	}
cA:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	dY = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
cB:
	bK = base.I64_extend_i32_u(dY) | -2212217395085312
	goto af
ck:
	g9 = 9221120237041090560
	goto cl
ak:
	kF = 0
	dW = Fn2516(m, kF, 4)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, _consts[94]))
	b8 = dW + kG
	ha = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(b8))) = base.F64_lt(aj, float64(0))
	if uint64(ha) < 4294967296 {
		goto cC
	}
	dX = 2
cD:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = dX
	dY = dW
	goto cB
cC:
	dX = 1
	goto cD
cm:
	hb = -2243003720663040
	goto cn
co:
	d0 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	d1 = base.I32_wrap_i64(hf)
	if d1&-129 != 67 {
		goto cE
	}
	if d0&-129 == 67 {
		rj = *(*int64)(unsafe.Add(a, uint32(a4)+8))
		*(*int64)(unsafe.Add(a, uint32(ar)+24)) = rj
		rk = *(*int64)(unsafe.Add(a, uint32(a4)))
		*(*int64)(unsafe.Add(a, uint32(ar)+16)) = rk
		rl = *(*int64)(unsafe.Add(a, uint32(aN)))
		*(*int64)(unsafe.Add(a, uint32(ar))) = rl
		rm = *(*int64)(unsafe.Add(a, uint32(aN)+8))
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = rm
		kL = Fn2629(m, ar+16, ar)
		a = m.M
		bk = kL
		goto t
	}
cE:
	if d1 != d0 {
		bk = 0
		goto t
	}
	oj = *(*float64)(unsafe.Add(a, uint32(a4)))
	ok = *(*float64)(unsafe.Add(a, uint32(aN)))
	bk = base.B2i32(base.I32_trunc_sat_f64_u(oj) == base.I32_trunc_sat_f64_u(ok))
	goto t
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = rq
	Fn2647(m, b+3888, b+1960, 95464, 1227968)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	rr = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = rs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	d2 = 72
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[131]))))
	b9 = bh * 12
	bl = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[132])))
	kN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[133])))
	if uint32(kN) <= uint32(bl) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[132]))) = bl + d3
	kO = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(kO+int32(uint32(bl)>>4)))) = uint8(d2)
	aO = bl
cG:
	bm = f + aO
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aO + 16
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ru
	d4 = b + 1944
	ak = *(*float64)(unsafe.Add(a, uint32(d4)))
	hg = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	hh = hg + -1
	if 3 < uint64(hh) {
		goto w
	}
	switch base.I32_wrap_i64(hh) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto cH
	}
	hi = base.I64_reinterpret_f64(ak)
	if 18444492273895866367 < uint64(hi) {
		goto cI
	}
	hj = hi
cJ:
	bM = hj
al:
	kS = 0
	kT = *(*int32)(unsafe.Add(a, _consts[94]))
	d8 = kT + aO
	*(*int32)(unsafe.Add(a, uint32(d8))) = 1
	if bM == 0 {
		goto cK
	}
	hl = bM
cL:
	*(*int64)(unsafe.Add(a, uint32(d8+kS)+16)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = rw
	d9 = b + 1928
	al = *(*float64)(unsafe.Add(a, uint32(d9)))
	hm = *(*int64)(unsafe.Add(a, uint32(d9)+8))
	hn = hm + -1
	if 3 < uint64(hn) {
		goto x
	}
	switch base.I32_wrap_i64(hn) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cM
	}
	ho = base.I64_reinterpret_f64(al)
	if 18444492273895866367 < uint64(ho) {
		goto cN
	}
	hp = ho
cO:
	bN = hp
am:
	kW = *(*int32)(unsafe.Add(a, _consts[94]))
	ed = kW + aO
	*(*int32)(unsafe.Add(a, uint32(ed))) = 2
	if bN == 0 {
		goto cP
	}
	hr = bN
cQ:
	*(*int64)(unsafe.Add(a, uint32(ed+8)+16)) = hr
	*(*int32)(unsafe.Add(a, uint32(bm))) = 2
	hs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = hs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hs
	rx = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rx
	Fn1113(m, b+3872, b+1912)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = rz
	goto cq
cF:
	kP = Fn2538(m, d3, d2)
	a = m.M
	aO = kP
	goto cG
w:
	bM = hg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ak)) | -2251799813685248
	goto al
cH:
	if base.F64_ge(ak, float64(0)) == 0 {
		goto cR
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		goto w
	}
cR:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	d7 = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
cS:
	bM = base.I64_extend_i32_u(d7) | -2212217395085312
	goto al
cI:
	hj = 9221120237041090560
	goto cJ
an:
	kQ = 0
	d5 = Fn2516(m, kQ, 4)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, _consts[94]))
	ca = d5 + kR
	hk = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(ca))) = base.F64_lt(ak, float64(0))
	if uint64(hk) < 4294967296 {
		goto cT
	}
	d6 = 2
cU:
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = d6
	d7 = d5
	goto cS
cT:
	d6 = 1
	goto cU
cK:
	hl = -2243003720663040
	goto cL
x:
	bN = hm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(al)) | -2251799813685248
	goto am
cM:
	if base.F64_ge(al, float64(0)) == 0 {
		goto cV
	}
	if base.F64_lt(al, float64(4.294967296e+09)) != 0 {
		goto x
	}
cV:
	if base.F64_ge(al, float64(2.251799813685248e+15)) == 0 {
		goto ao
	}
	if base.F64_lt(al, float64(2.251804108652544e+15)) == 0 {
		goto ao
	}
	ec = base.I32_trunc_sat_f64_u(base.F64_add(al, float64(-2.251799813685248e+15)))
cW:
	bN = base.I64_extend_i32_u(ec) | -2212217395085312
	goto am
cN:
	hp = 9221120237041090560
	goto cO
ao:
	kU = 0
	ea = Fn2516(m, kU, 4)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, _consts[94]))
	cb = ea + kV
	hq = base.I64_trunc_sat_f64_u(base.F64_abs(al))
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = hq
	*(*int32)(unsafe.Add(a, uint32(cb))) = base.F64_lt(al, float64(0))
	if uint64(hq) < 4294967296 {
		goto cX
	}
	eb = 2
cY:
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = eb
	ec = ea
	goto cW
cX:
	eb = 1
	goto cY
cP:
	hr = -2243003720663040
	goto cQ
u:
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if rH != 1 {
		goto ap
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if rI != 1 {
		goto ap
	}
	ol = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	om = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	eg = base.F64_gt(ol, om)
cZ:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(eg)
	goto ag
cr:
	if c6 != 0 {
		goto c0
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4607182418800017408
	goto u
cs:
	fJ = cV
	goto ct
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rG
	ef = Fn2522(m, b+1880)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	if ef != 0 {
		goto c1
	}
	fK = float64(1)
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fK
	if ef != 0 {
		goto ag
	}
	goto u
c1:
	fK = float64(0)
	goto c2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rM
	kZ = Fn2641(m, b+1864, b+1848)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	eg = base.B2i32(kZ == 1)
	goto cZ
ah:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hu
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = rR
	goto v
cu:
	if c7 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = rP
	k1 = Fn2522(m, b+1832)
	a = m.M
	if k1 == 0 {
		goto v
	}
	goto ah
ai:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if 1 < uint64(hw+-1) {
		goto c3
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto aq
	}
	goto b
cv:
	if hv == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = r1
	k4 = Fn2522(m, b+1752)
	a = m.M
	if k4 == 0 {
		goto b
	}
	goto ai
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = r5
	Fn2647(m, b+3824, b+1720, 98800, 1228616)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hy
	c8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c8
	hz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hx
	a5 = b + 1704
	aP = b + 1688
	k7 = m.G0
	as = k7 - 32
	m.G0 = as
	hA = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if hA != c8 {
		goto c4
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	on = *(*float64)(unsafe.Add(a, uint32(a5)))
	oo = *(*float64)(unsafe.Add(a, uint32(aP)))
	bn = base.B2i32(r6 == 1) & base.F64_eq(on, oo)
y:
	m.G0 = as + 32
	if bn == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = sc
	Fn2647(m, b+3792, b+1672, 95520, 1228688)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = se
	Fn2647(m, b+3776, b+1656, 98744, 1228760)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = sg
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hD
	a6 = b + 1640
	aQ = b + 1624
	lb = m.G0
	at = lb - 32
	m.G0 = at
	hF = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if hF != 1 {
		goto c5
	}
	sh = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	or = *(*float64)(unsafe.Add(a, uint32(a6)))
	os = *(*float64)(unsafe.Add(a, uint32(aQ)))
	bo = base.B2i32(sh == 1) & base.F64_eq(or, os)
z:
	m.G0 = at + 32
	if bo == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = sn
	Fn2647(m, b+3760, b+1608, 95536, 1228832)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = sp
	Fn2647(m, b+3744, b+1592, 98752, 1228904)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = sr
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hI
	a7 = b + 1576
	aR = b + 1560
	lf = m.G0
	au = lf - 32
	m.G0 = au
	hK = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if hK != 1 {
		goto c6
	}
	ss = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	ov = *(*float64)(unsafe.Add(a, uint32(a7)))
	ow = *(*float64)(unsafe.Add(a, uint32(aR)))
	bp = base.B2i32(ss == 1) & base.F64_eq(ov, ow)
A:
	m.G0 = au + 32
	if bp == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = sy
	Fn2647(m, b+3728, b+1544, 95552, 1228976)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = sA
	Fn2647(m, b+3712, b+1528, 98744, 1229048)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hN
	a8 = b + 1512
	aS = b + 1496
	lj = m.G0
	av = lj - 32
	m.G0 = av
	hP = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if hP != 1 {
		goto c7
	}
	sD = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	oz = *(*float64)(unsafe.Add(a, uint32(a8)))
	oA = *(*float64)(unsafe.Add(a, uint32(aS)))
	bq = base.B2i32(sD == 1) & base.F64_eq(oz, oA)
B:
	m.G0 = av + 32
	if bq == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = sJ
	Fn2647(m, b+3696, b+1480, 95568, 1229120)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = sL
	Fn2647(m, b+3680, b+1464, 98752, 1229192)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hS
	a9 = b + 1448
	aT = b + 1432
	ln = m.G0
	aw = ln - 32
	m.G0 = aw
	hU = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if hU != 1 {
		goto c8
	}
	sO = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	oD = *(*float64)(unsafe.Add(a, uint32(a9)))
	oE = *(*float64)(unsafe.Add(a, uint32(aT)))
	br = base.B2i32(sO == 1) & base.F64_eq(oD, oE)
C:
	m.G0 = aw + 32
	if br != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = sU
	Fn2647(m, b+3664, b+1416, 98816, 1229264)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hW
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = sW
	Fn1726(m, b+4688, b+1400, b+1384)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hY
	Fn2647(m, b+3648, b+1368, 98832, 1229336)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = sY
	Fn2647(m, b+3632, b+1352, 98744, 1229408)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s0
	Fn2647(m, b+4672, b+1336, 98752, 1229480)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = s8
	Fn1722(m, b+3616, b+1320, b+1304, b+1288, b+1272)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ta
	Fn2647(m, b+3600, b+1256, 98848, 1229552)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h4
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = tc
	Fn1726(m, b+3584, b+1240, b+1224)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if td != 1 {
		goto ar
	}
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if te != 1 {
		goto ar
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	oI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if base.F64_gt(oH, oI) != 0 {
		goto as
	}
	goto R
c3:
	if hw == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = r3
	k5 = Fn2522(m, b+1736)
	a = m.M
	if k5 == 0 {
		goto b
	}
	goto aq
c4:
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ei = base.I32_wrap_i64(hA)
	if ei&-129 != 67 {
		goto c9
	}
	if eh&-129 == 67 {
		r7 = *(*int64)(unsafe.Add(a, uint32(a5)+8))
		*(*int64)(unsafe.Add(a, uint32(as)+24)) = r7
		r8 = *(*int64)(unsafe.Add(a, uint32(a5)))
		*(*int64)(unsafe.Add(a, uint32(as)+16)) = r8
		r9 = *(*int64)(unsafe.Add(a, uint32(aP)))
		*(*int64)(unsafe.Add(a, uint32(as))) = r9
		sa = *(*int64)(unsafe.Add(a, uint32(aP)+8))
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = sa
		k8 = Fn2629(m, as+16, as)
		a = m.M
		bn = k8
		goto y
	}
c9:
	if ei != eh {
		bn = 0
		goto y
	}
	op = *(*float64)(unsafe.Add(a, uint32(a5)))
	oq = *(*float64)(unsafe.Add(a, uint32(aP)))
	bn = base.B2i32(base.I32_trunc_sat_f64_u(op) == base.I32_trunc_sat_f64_u(oq))
	goto y
c5:
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ek = base.I32_wrap_i64(hF)
	if ek&-129 != 67 {
		goto da
	}
	if ej&-129 == 67 {
		si = *(*int64)(unsafe.Add(a, uint32(a6)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = si
		sj = *(*int64)(unsafe.Add(a, uint32(a6)))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = sj
		sk = *(*int64)(unsafe.Add(a, uint32(aQ)))
		*(*int64)(unsafe.Add(a, uint32(at))) = sk
		sl = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = sl
		lc = Fn2629(m, at+16, at)
		a = m.M
		bo = lc
		goto z
	}
da:
	if ek != ej {
		bo = 0
		goto z
	}
	ot = *(*float64)(unsafe.Add(a, uint32(a6)))
	ou = *(*float64)(unsafe.Add(a, uint32(aQ)))
	bo = base.B2i32(base.I32_trunc_sat_f64_u(ot) == base.I32_trunc_sat_f64_u(ou))
	goto z
c6:
	el = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	em = base.I32_wrap_i64(hK)
	if em&-129 != 67 {
		goto db
	}
	if el&-129 == 67 {
		st = *(*int64)(unsafe.Add(a, uint32(a7)+8))
		*(*int64)(unsafe.Add(a, uint32(au)+24)) = st
		su = *(*int64)(unsafe.Add(a, uint32(a7)))
		*(*int64)(unsafe.Add(a, uint32(au)+16)) = su
		sv = *(*int64)(unsafe.Add(a, uint32(aR)))
		*(*int64)(unsafe.Add(a, uint32(au))) = sv
		sw = *(*int64)(unsafe.Add(a, uint32(aR)+8))
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = sw
		lg = Fn2629(m, au+16, au)
		a = m.M
		bp = lg
		goto A
	}
db:
	if em != el {
		bp = 0
		goto A
	}
	ox = *(*float64)(unsafe.Add(a, uint32(a7)))
	oy = *(*float64)(unsafe.Add(a, uint32(aR)))
	bp = base.B2i32(base.I32_trunc_sat_f64_u(ox) == base.I32_trunc_sat_f64_u(oy))
	goto A
c7:
	en = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	eo = base.I32_wrap_i64(hP)
	if eo&-129 != 67 {
		goto dc
	}
	if en&-129 == 67 {
		sE = *(*int64)(unsafe.Add(a, uint32(a8)+8))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = sE
		sF = *(*int64)(unsafe.Add(a, uint32(a8)))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = sF
		sG = *(*int64)(unsafe.Add(a, uint32(aS)))
		*(*int64)(unsafe.Add(a, uint32(av))) = sG
		sH = *(*int64)(unsafe.Add(a, uint32(aS)+8))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = sH
		lk = Fn2629(m, av+16, av)
		a = m.M
		bq = lk
		goto B
	}
dc:
	if eo != en {
		bq = 0
		goto B
	}
	oB = *(*float64)(unsafe.Add(a, uint32(a8)))
	oC = *(*float64)(unsafe.Add(a, uint32(aS)))
	bq = base.B2i32(base.I32_trunc_sat_f64_u(oB) == base.I32_trunc_sat_f64_u(oC))
	goto B
c8:
	ep = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eq = base.I32_wrap_i64(hU)
	if eq&-129 != 67 {
		goto dd
	}
	if ep&-129 == 67 {
		sP = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(aw)+24)) = sP
		sQ = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(aw)+16)) = sQ
		sR = *(*int64)(unsafe.Add(a, uint32(aT)))
		*(*int64)(unsafe.Add(a, uint32(aw))) = sR
		sS = *(*int64)(unsafe.Add(a, uint32(aT)+8))
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = sS
		lo = Fn2629(m, aw+16, aw)
		a = m.M
		br = lo
		goto C
	}
dd:
	if eq != ep {
		br = 0
		goto C
	}
	oF = *(*float64)(unsafe.Add(a, uint32(a9)))
	oG = *(*float64)(unsafe.Add(a, uint32(aT)))
	br = base.B2i32(base.I32_trunc_sat_f64_u(oF) == base.I32_trunc_sat_f64_u(oG))
	goto C
as:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h6
	Fn2647(m, b+3568, b+1000, 98872, 1229624)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = da
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = tm
	Fn1715(m, b+3552, b+984, b+968, b+952)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h7
	Fn2647(m, b+3536, b+936, 98728, 1229696)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = to
	Fn2647(m, b+4640, b+920, 98744, 1229768)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = tq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ts
	Fn2647(m, b+4608, b+904, 98752, 1229840)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = tA
	Fn1722(m, b+3520, b+888, b+872, b+856, b+840)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	tB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = tC
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ti
	lx = Fn2641(m, b+1208, b+1192)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 1 {
		goto R
	}
	goto as
bh:
	lQ = Fn2538(m, es, 72)
	a = m.M
	ba = lQ
	goto bi
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t5
	Fn2647(m, b+3424, b+648, 72696, 1230272)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(i)))
	oK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	ew = base.B2i32(t8 == 1) & base.F64_eq(oK, float64(1))
	fU = base.F64_convert_i32_u(ew)
	in = 2
	if ew != 1 {
		db = in
		cW = fU
		goto L
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if lV == 0 {
		goto de
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ip
	Fn2647(m, b+3408, b+632, 68536, 1230344)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = iq
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = it
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = is
	Fn2647(m, b+3392, b+616, 98904, 1230416)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ua
	Fn2647(m, b+4592, b+600, 98920, 1230488)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	oL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	lZ = 3
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex<<1)+uint32(_consts[131]))))
	cd = ex * 12
	bu = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[132])))
	l4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[133])))
	if uint32(l4) <= uint32(bu) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[132]))) = bu + ey
	l5 = *(*int32)(unsafe.Add(a, _consts[134]))
	l6 = 7
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(bu)>>4)))) = uint8(l6)
	bv = bu
dg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = base.F64_convert_i32_u(bv)
	l8 = 0
	l9 = *(*int32)(unsafe.Add(a, _consts[94]))
	bw = l9 + bv
	*(*uint16)(unsafe.Add(a, uint32(bw)+2)) = uint16(lZ)
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(l8)
	*(*int64)(unsafe.Add(a, uint32(bw)+4)) = 65536
	ez = bv + 16
	eA = 2147483647
	if uint32(ez) < uint32(eA) {
		goto dh
	}
	eB = eA
di:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eB
	oM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	ax = f + base.I32_trunc_sat_f64_u(oM)
	oN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(ax)+24)) = oN
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*uint8)(unsafe.Add(a, uint32(ax)+16)) = uint8(uc)
	oO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(ax)+32)) = oO
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*uint8)(unsafe.Add(a, uint32(ax)+17)) = uint8(ud)
	*(*uint8)(unsafe.Add(a, uint32(ax)+18)) = uint8(ub)
	*(*float64)(unsafe.Add(a, uint32(ax)+40)) = oL
	ma = 3
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(ma)
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	if eC != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	mb = 0
	mc = m.G0
	ay = mc - 32
	m.G0 = ay
	md = *(*int32)(unsafe.Add(a, _consts[94]))
	bb = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[167])))
	ce = Fn2607(m, bb, bb)
	a = m.M
	eD = bb << 3
	if eD == mb {
		goto dk
	}
	cf = *(*int32)(unsafe.Add(a, _consts[94]))
	me = *(*int32)(unsafe.Add(a, uint32(cf+ce)+4))
	base.MemoryCopy(m, cf+me, cf+98968, eD)
dk:
	if bb < 1 {
		goto dl
	}
	mf = 0
	mg = *(*int32)(unsafe.Add(a, _consts[94]))
	cg = 98968
	ch = mf
	ci = mg
dm:
	iw = *(*int64)(unsafe.Add(a, uint32(ci+cg)))
	if iw&-8796093022208 != -1618481116086272 {
		eE = ci
		goto dn
	}
	mh = Fn2616(m, base.I32_wrap_i64(iw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ay)+16)) = base.F64_convert_i32_u(mh)
	ix = 72
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = ix
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = ix
	ue = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(ay))) = ue
	Fn2613(m, ce, ch, ay)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, _consts[94]))
	eE = mi
dn:
	eF = ch + 1
	if bb != eF {
		cg = cg + 8
		ch = eF
		ci = eE
		goto dm
	}
dl:
	m.G0 = ay + 32
	iy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = iy
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = uh
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iy
	Fn1489(m, b+3360, b+584, 1063376, b+568)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
do:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = un
	Fn1715(m, b+3344, b+552, b+536, b+520)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	uo = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = up
dp:
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uJ
	db = in
	cW = fU
	goto L
bj:
	if bO == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t3
	lT = Fn2522(m, b+664)
	a = m.M
	if lT == 0 {
		goto N
	}
	goto M
de:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iA
	Fn2647(m, b+3328, b+504, 98904, 1230560)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ur
	Fn2647(m, b+3312, b+488, 98920, 1230632)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	eG = b + 3296
	mn = 3
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH<<1)+uint32(_consts[131]))))
	cj = eH * 12
	bx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132])))
	mo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[133])))
	if uint32(mo) <= uint32(bx) {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132]))) = bx + eI
	mp = *(*int32)(unsafe.Add(a, _consts[134]))
	mq = 7
	*(*uint8)(unsafe.Add(a, uint32(mp+int32(uint32(bx)>>4)))) = uint8(mq)
	by = bx
dr:
	*(*int64)(unsafe.Add(a, uint32(eG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(eG))) = base.F64_convert_i32_u(by)
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[94]))
	bz = mt + by
	*(*uint16)(unsafe.Add(a, uint32(bz)+2)) = uint16(mn)
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(ms)
	*(*int64)(unsafe.Add(a, uint32(bz)+4)) = 65536
	eJ = by + 16
	eK = 2147483647
	if uint32(eJ) < uint32(eK) {
		goto ds
	}
	eL = eK
dt:
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = eL
	us = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ut
	oP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	az = f + base.I32_trunc_sat_f64_u(oP)
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = oQ
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(uu)
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(az)+32)) = oR
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(az)+17)) = uint8(uv)
	oS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(az)+40)) = oS
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(az)+18)) = uint8(uw)
	mu = 3
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(mu)
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	if eM != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	mv = 0
	mw = m.G0
	aA = mw - 32
	m.G0 = aA
	mx = *(*int32)(unsafe.Add(a, _consts[94]))
	bc = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[169])))
	ck = Fn2607(m, bc, bc)
	a = m.M
	eN = bc << 3
	if eN == mv {
		goto dv
	}
	cl = *(*int32)(unsafe.Add(a, _consts[94]))
	my = *(*int32)(unsafe.Add(a, uint32(cl+ck)+4))
	base.MemoryCopy(m, cl+my, cl+99008, eN)
dv:
	if bc < 1 {
		goto dw
	}
	mz = 0
	mA = *(*int32)(unsafe.Add(a, _consts[94]))
	cm = 99008
	cn = mz
	co = mA
dx:
	iF = *(*int64)(unsafe.Add(a, uint32(co+cm)))
	if iF&-8796093022208 != -1618481116086272 {
		eO = co
		goto dy
	}
	mB = Fn2616(m, base.I32_wrap_i64(iF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aA)+16)) = base.F64_convert_i32_u(mB)
	iG = 72
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = iG
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = iG
	ux = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(aA))) = ux
	Fn2613(m, ck, cn, aA)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, _consts[94]))
	eO = mC
dy:
	eP = cn + 1
	if bc != eP {
		cm = cm + 8
		cn = eP
		co = eO
		goto dx
	}
dw:
	m.G0 = aA + 32
	iH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = iH
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(ck)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iH
	Fn1489(m, b+3264, b+472, 1063448, b+456)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	eQ = 72
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(ev<<1)+uint32(_consts[131]))))
	cp = ev * 12
	bA = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[132])))
	mE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[133])))
	if uint32(mE) <= uint32(bA) {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[132]))) = bA + eR
	mF = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(mF+int32(uint32(bA)>>4)))) = uint8(eQ)
	bd = bA
dB:
	bB = f + bd
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bd + 16
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uC
	eS = b + 440
	am = *(*float64)(unsafe.Add(a, uint32(eS)))
	iI = *(*int64)(unsafe.Add(a, uint32(eS)+8))
	iJ = iI + -1
	if 3 < uint64(iJ) {
		goto D
	}
	switch base.I32_wrap_i64(iJ) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto dC
	}
	iK = base.I64_reinterpret_f64(am)
	if 18444492273895866367 < uint64(iK) {
		goto dD
	}
	iL = iK
dE:
	bP = iL
at:
	mJ = 0
	mK = *(*int32)(unsafe.Add(a, _consts[94]))
	eW = mK + bd
	*(*int32)(unsafe.Add(a, uint32(eW))) = 1
	if bP == 0 {
		goto dF
	}
	iN = bP
dG:
	*(*int64)(unsafe.Add(a, uint32(eW+mJ)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1
	iO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = iO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(bd)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = uF
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iO
	Fn1169(m, b+3248, b+424, b+408)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	uG = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = uH
	goto dp
df:
	l7 = Fn2538(m, ey, 7)
	a = m.M
	bv = l7
	goto dg
dh:
	eB = ez
	goto di
dj:
	*(*uint16)(unsafe.Add(a, uint32(ax)+6)) = uint16(eC)
	goto do
dq:
	mr = Fn2538(m, eI, 7)
	a = m.M
	by = mr
	goto dr
ds:
	eL = eJ
	goto dt
du:
	*(*uint16)(unsafe.Add(a, uint32(az)+6)) = uint16(eM)
	goto dz
dA:
	mG = Fn2538(m, eR, eQ)
	a = m.M
	bd = mG
	goto dB
D:
	bP = iI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(am)) | -2251799813685248
	goto at
dC:
	if base.F64_ge(am, float64(0)) == 0 {
		goto dH
	}
	if base.F64_lt(am, float64(4.294967296e+09)) != 0 {
		goto D
	}
dH:
	if base.F64_ge(am, float64(2.251799813685248e+15)) == 0 {
		goto au
	}
	if base.F64_lt(am, float64(2.251804108652544e+15)) == 0 {
		goto au
	}
	eV = base.I32_trunc_sat_f64_u(base.F64_add(am, float64(-2.251799813685248e+15)))
dI:
	bP = base.I64_extend_i32_u(eV) | -2212217395085312
	goto at
dD:
	iL = 9221120237041090560
	goto dE
au:
	mH = 0
	eT = Fn2516(m, mH, 4)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, _consts[94]))
	cq = eT + mI
	iM = base.I64_trunc_sat_f64_u(base.F64_abs(am))
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = iM
	*(*int32)(unsafe.Add(a, uint32(cq))) = base.F64_lt(am, float64(0))
	if uint64(iM) < 4294967296 {
		goto dJ
	}
	eU = 2
dK:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = eU
	eV = eT
	goto dI
dJ:
	eU = 1
	goto dK
dF:
	iN = -2243003720663040
	goto dG
bk:
	if eX == 6 {
		goto dL
	}
	fV = float64(0)
dM:
	fW = fV
	goto bp
bm:
	mR = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(eY+mR)))
	if aH == 0 {
		iQ = 0
		*(*int64)(unsafe.Add(a, uint32(E)+40)) = iQ
		*(*int64)(unsafe.Add(a, uint32(E)+32)) = iQ
		goto f
	}
	if !(18444492273895866367 < uint64(aH)) {
		*(*int64)(unsafe.Add(a, uint32(E)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(E)+32)) = aH
		goto f
	}
	if aH&4398046511104 != 0 {
		Fn2517(m, E+32, aH)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(E)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto f
bo:
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aU))) = 4665148671816368128
	goto O
bn:
	uR = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = uS
	Fn1316(m, E+32, E)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 195
	oU = *(*float64)(unsafe.Add(a, uint32(E)+32))
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(oU))
	goto O
dL:
	fV = float64(1)
	goto dM
dN:
	Q = V
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	if base.F64_gt(aY, float64(0)) != 0 {
		goto dO
	}
	ct = 0
dP:
	aF = ct
	V = ct
	goto bs
dO:
	ct = -1
	goto dP
j:
	iW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iW
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u4
	Fn1716(m, b+3104, b+296, b+280)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = u6
	goto bv
bt:
	if aI&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
		e0 = b + 3152
		*(*int64)(unsafe.Add(a, uint32(e0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	goto k
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vl
	Fn1564(m, b+3056, b+216, 98904, b+200, 1231064, 1)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	vm = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = vn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vp
	Fn2647(m, b+3040, b+184, 91488, 1231136)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = vr
	Fn2647(m, b+3024, b+168, 98944, 1231208)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	vs = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vt
	m9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if m9 != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	Fn2536(m, 42, 67584)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto d
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vx
	Fn1564(m, b+3008, b+152, 98920, b+136, 1231280, 1)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = vy
	oX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	fX = base.F64_add(oX, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fX
	vz = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = vA
	i4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i4
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = i4
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	nc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(oY, base.F64_convert_i32_u(nc)) != 0 {
		cs = V
		aY = fX
		goto br
	}
	goto dN
aS:
	if cu&255 == 0 {
		cv = 0
		be = e
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = vE
	e1 = Fn2522(m, b+120)
	a = m.M
	cv = e1
	be = e1
	goto H
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = vO
	Fn1564(m, b+2992, b+104, 72440, b+88, 1231352, 1)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	vP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = i8
	o0 = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = o0
	if i8 != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	Fn2536(m, 42, 67584)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto d
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = h
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vU
	Fn1564(m, b+2976, b+72, 67872, b+56, 1231424, 1)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	vV = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = vW
	if b2 != 0 {
		goto aM
	}
	vX = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	cw = aB
	cx = aC
	cy = d
	cz = v
	cA = k
	cB = l
	cY = u
	cC = n
	cD = o
	cE = p
	cF = i
	cG = q
	cH = r
	cI = j
	cJ = w
	cK = x
	cL = s
	cM = t
	bC = y
	cN = c
	bD = z
	cO = f
	cZ = h
	i9 = vX
	goto G
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cZ
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v1
	Fn1564(m, b+2960, b+24, 69816, b+8, 1231496, 1)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bD))) = 4611686018427387904
	nA = 1
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(nA)
	goto h
aN:
	ja = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ja
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
	goto aO
aK:
	fb = int32(v6)
	m.G0 = b
	fc = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = b + 2956
	fe = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if fe == 0 {
		goto av
	}
	if fd == 0 {
		goto av
	}
	nE = *(*int32)(unsafe.Add(a, uint32(cP)))
	if nE == fd {
		goto dS
	}
	cQ = 0
dT:
	if cQ != 0 {
		o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		nF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		nG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		nH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		nI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		nJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		nK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		nL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		nM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		nN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		nO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		nP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		nQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		nR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		nS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		nT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		nU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		nV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
		nW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		nX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		nY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		nZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		dc = cQ
		g = nY
		e = nZ
		G = nX
		F = nW
		N = nV
		O = nU
		R = o2
		P = nT
		T = nS
		U = nR
		X = nQ
		Y = nP
		Z = nO
		aa = nN
		ab = nM
		an = nL
		bQ = nK
		bR = nJ
		bS = nI
		bT = nG
		bU = nH
		bV = nF
		cR = o1
		dd = fc
		goto aw
	}
	Fn21(m, cP, fc)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	cQ = fe
	goto dT
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var lU, b, lV, lW, lX, lY, lZ, dI, dJ, dK, l7, b1, l8, l9, d, dL int32
	var b2, ma, mb, mc, dM, md, me, dN, mf, mg, e, dO, b3, mh, mi, mj int32
	var dP, mk, ml, dQ, mm, Q, j, mn, mo, dR, mp, aM, aa, mq, y, dS int32
	var dT, mr, a3, aN, ab, ms, z, dU, dV, mt, a4, mu, dW, dX, dY, b4 int32
	var a5, mv, mw, mx, ac, a6, dZ, my, d0, mz, b5, d1, d2, mA, mB, d3 int32
	var d4, mC, d5, mD, b6, d6, d7, mE, d8, mF, mG, mH, mI, mJ, d9, ea int32
	var eb, mK, aO, ad, mL, A, ec, ed, mM, a7, mN, mO, ee, ef, eg, mP int32
	var mQ, aP, ae, mR, B, eh, ei, mS, a8, ej, ek, b7, a9, mT, mU, mV int32
	var mW, af, mX, el, ba, em, en, mY, eo, mZ, b8, ep, eq, m0, m1, er int32
	var m2, m3, es, et, b9, bb, m4, m5, m6, m7, bc, m8, m9, bd, eu, ev int32
	var ew, R, na, nb, ex, nc, nd, C, ne, aQ, ca, ey, cb, nf, ng, nh int32
	var cc, cd, ce, ni, nj, ez, eA, nk, nl, nm, aR, ag, nn, D, eB, eC int32
	var no, be, eD, eE, cf, bf, np, nq, nr, ns, ah, nt, eF, bg, eG, eH int32
	var nu, eI, nv, cg, eJ, eK, nw, nx, eL, ny, nz, nA, nB, bh, nC, nD int32
	var nE, i, f, ch, nF, nG, ci, nH, nI, nJ, eM, eN, eO, nK, nL, eP int32
	var eQ, eR, nM, nN, nO, eS, eT, eU, nP, nQ, bi, eV, eW, nR, eX, eY int32
	var eZ, e0, cj, bj, nS, nT, nU, bk, bl, nV, nW, e1, e2, ck, bm, nX int32
	var nY, nZ, n0, bn, n1, n2, bo, e3, e4, e5, bp, n3, e6, n4, n5, E int32
	var n6, aS, cl, e7, cm, n7, n8, n9, cn, co, cp, oa, ob, e8, e9, oc int32
	var od, oe, of, bq, fa, fb, og, fc, fd, fe, ff, cq, br, oh, oi, oj int32
	var bs, bt, ok, ol, fg, fh, cr, bu, om, on, oo, op, bv, oq, or, bw int32
	var fi, fj, fk, bx, os, fl, ot, ou, F, ov, aT, cs, fm, ct, ow, ox int32
	var oy, cu, cv, cw, oz, oA, fn, fo, oB, oC, oD, oE, oF, oG, oH, oI int32
	var fp, fq, fr, oJ, oK, fs, ft, fu, oL, fv, fw, fx, oM, oN, fy, fz int32
	var fA, fB, fC, oO, oP, oQ, oR, oS, oT, fD, fE, oU, oV, oW, oX, oY int32
	var oZ, o0, by, fF, fG, cx, bz, o1, o2, o3, bA, bB, o4, o5, fH, fI int32
	var cy, bC, o6, o7, o8, o9, bD, pa, pb, bE, fJ, fK, fL, bF, pc, fM int32
	var pd, pe, G, pf, aU, cz, fN, cA, pg, ph, pi, cB, cC, cD, pj, pk int32
	var fO, fP, pl, pm, pn, cE, fQ, fR, cF, bG, po, pp, pq, pr, ai, ps int32
	var fS, bH, fT, fU, pt, fV, pu, cG, fW, fX, pv, pw, fY, px, py, fZ int32
	var pz, f0, f1, pA, pB, pC, pD, pE, f2, f3, cH, bI, pF, pG, pH, aV int32
	var bJ, f4, pI, f5, pJ, cI, f6, f7, pK, pL, f8, pM, pN, pO, bK, pP int32
	var f9, ga, pQ, pR, pS, pT, cJ, pU, pV, pW, pX, pY, gb, pZ, p0, p1 int32
	var gc, gd, ge, p2, p3, gf, gg, gh, p4, gi, gj, gk, p5, p6, gl, gm int32
	var gn, gp, gq, p7, p8, p9, qa, qb, qc, gr, qd, qe, qf, gs, gt, gu int32
	var gv, qg, gw, qh, qi, g, gx, cK, qj, qk, ql, gy, qm, qn, qo, gz int32
	var qp, qq, h, gA, cL, qr, qs, qt, gB, qu, qv, qw, cM, gC, qx, qy int32
	var gD, gE, gF, qz, qA, gG, gH, gI, qB, gJ, gK, gL, qC, qD, gM, gN int32
	var gO, gP, gQ, qE, qF, qG, qH, qI, qJ, qK, qL, gR, gS, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, gT, aW, aj, qX, H, gU, gV, qY int32
	var bL, qZ, q0, q1, q2, gW, gX, gY, q3, q4, q5, gZ, g0, g1, q6, q7 int32
	var bM, g2, q8, q9, ra, g3, g4, g5, rb, rc, rd, re, g6, g7, cN, bN int32
	var rf, rg, rh, ri, ak, rj, g8, bO, g9, ha, rk, hb, rl, cO, hc, hd int32
	var rm, rn, he, ro, rp, rq, rr, rs int32
	var c, hf, hg, rt, ru, rv, rw, rx, hh, ry, rz, rA, hi, rB, rC, hj int64
	var S, hk, hl, rD, rE, rF, rG, rH, rI, rJ, hm, rK, rL, rM, hn, T int64
	var ho, hp, rN, rO, rP, rQ, rR, rS, rT, cP, hq, hr, hs, rU, rV, rW int64
	var rX, rY, rZ, ht, r0, hu, r1, cQ, r2, r3, aX, r4, cR, r5, r6, hv int64
	var hw, r7, r8, r9, sa, sb, cS, sc, sd, hx, hy, se, sf, sg, sh, si int64
	var sj, sk, sl, sm, hz, hA, hB, hC, hD, hE, hF, bP, hG, sn, so, hH int64
	var hI, hJ, hK, hL, bQ, hM, I, hN, hO, hP, sp, hQ, hR, k, sq, sr int64
	var hS, ss, st, hT, su, sv, sw, hU, sx, sy, sz, sA, sB, hV, sC, sD int64
	var sE, hW, sF, sG, sH, sI, sJ, hX, hY, sK, sL, hZ, sM, sN, sO, h0 int64
	var sP, sQ, sR, sS, sT, h1, h2, h3, h4, h5, sU, sV, sW, sX, sY, sZ int64
	var s0, h6, h7, h8, h9, ia, bR, ib, ic, id, ie, ig, ih, s1, ii, s2 int64
	var ij, ik, s3, il, s4, s5, s6, s7, s8, s9, ta, tb, tc, im, in, td int64
	var te, io, tf, tg, th, ti, tj, tk, tl, tm, tn, ip, iq, ir, is, it int64
	var bS, iu, iv, iw, ix, iy, iz, to, tp, tq, tr, ts, tt, tu, tv, tw int64
	var tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM int64
	var tN, tO, iA, tP, cT, iB, iC, tQ, tR, tS, tT, tU, tV, tW, tX, tY int64
	var iD, tZ, t0, iE, t1, t2, t3, iF, t4, t5, t6, iG, iH, t7, t8, iI int64
	var t9, ua, ub, iJ, uc, ud, ue, uf, ug, uh, ui, uj, uk, iK, ul, um int64
	var un, uo, cU, J, iL, iM, up, uq, ur, us, iN, iO, ut, iP, uu, uv int64
	var uw, K, ux, uy, uz, uA, uB, uC, uD, uE, iQ, iR, iS, uF, uG, uH int64
	var uI, cV, L, iT, iU, uJ, uK, uL, uM, iV, iW, uN, iX, uO, uP, uQ int64
	var N, uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, iY, iZ, i0 int64
	var u3, i1, u4, u5, i2, u6, u7, u8, i3, u9, va, vb, vc, vd, ve, i4 int64
	var vf, vg, vh, vi, i5, i6, vj, vk, i7, vl, vm, vn, i8, vo, vp, vq int64
	var vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG int64
	var vH, vI, vJ, vK, i9, cW, O, ja, jb, vL, vM, vN, vO, vP, vQ, vR int64
	var vS, jc, jd, vT, je, vU, vV, vW, P, vX, vY, vZ, v0, v1, v2, v3 int64
	var v4, v5, v6, cX, v7, v8, jf, jg, jh, ji, jj, bT, jk, jl, v9, wa int64
	var jm, jn, jo, jp, wb, wc, wd, we, wf, wg, wh, wi, jq, jr, js, jt int64
	var ju, bU, jv, jw, wj, wk, wl, wm, wn, wo, wp, jx, jy, jz, jA, wq int64
	var wr, ws, wt, wu, wv, ww, cY, wx, wy, wz, wA, wB, wC, wD, wE, wF int64
	var wG, wH, p, n, wI, wJ, al, wK, wL, wM, jB, wN, jC, jD, wO, wP int64
	var wQ, wR, wS, jE, jF, wT, wU, wV, wW, wX, jG, wY, wZ, w0, w1, w2 int64
	var w3, jH, w4, w5, w6, w7, jI, jJ, w8, w9, jK, xa, xb, xc, jL, xd int64
	var xe, xf, xg, xh, xi, xj, jM, jN, xk, xl, xm, xn, xo, xp, xq, xr int64
	var xs, xt, xu, xv, jO, jP, xw, xx, jQ, jR, jS, xy, xz, xA, xB, xC int64
	var xD, xE, xF, xG, xH, xI, xJ, xK, jT, xL, xM, xN, jU, U, jV, jW int64
	var xO, xP, xQ, xR, xS, xT, xU, jX, xV, xW, xX, jY, V, jZ, j0, xY int64
	var xZ, x0, x1, x2, cZ, j1, x3, x4, x5, j2, x6, x7, c0, c1, c2, c3 int64
	var j3, j4, x8, x9, ya, yb, yc, j5, yd, ye, yf, yg, yh, yi, j6, yj int64
	var yk, yl, ym, j7, j8, yn, yo, j9, yp, yq, yr, ka, ys, yt, yu, yv int64
	var yw, yx, yy, yz, yA, kb, kc, yB, yC, kd, yD, yE, yF, yG, yH, yI int64
	var yJ, yK, yL, yM, yN, yO, ke, yP, yQ, yR, kf, W, X, yS, yT, c4 int64
	var kg, yU, yV, yW, yX, kh, c5, ki, yY, kj, yZ, y0, y1, y2, y3, c6 int64
	var y4, y5, y6, kk, y7, y8, kl, km, y9, za, zb, zc, zd, kn, ze, zf int64
	var zg, zh, zi, ko, kp, zj, zk, zl, zm, zn, kq, zo, zp, zq, zr, zs int64
	var zt, zu, zv, zw, zx, zy, kr, zz, zA, zB, zC, ks, kt, zD, zE, zF int64
	var zG, zH, ku, zI, zJ, zK, zL, zM, kv, zN, zO, zP, zQ, zR, zS, zT int64
	var zU, zV, kw, kx, ky, kz, kA, bV, kB, kC, kD, kE, kF, kG, zW, zX int64
	var zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8 int64
	var am, kH, c7, kI, z9, Aa, Ab, c8, Ac, Ad, kJ, c9, Ae, kK, bW, Af float64
	var Ag, da, Ah, Ai, Aj, Ak, Al, Am, An, Ao, q, r, an, kL, db, kM float64
	var Ap, Aq, Ar, As, At, ao, kN, dc, kO, Au, Av, Aw, Ax, s, Ay, Az float64
	var AA, AB, AC, AD, t, l, dd, kP, AE, AF, ap, kQ, de, kR, aq, kS float64
	var df, kT, ar, kU, dg, kV, aY, bX, kW, kX, kY, kZ, AG, AH, aZ, bY float64
	var k0, k1, AI, AJ, as, k2, dh, k3, at, k4, di, k5, k6, a0, k7, dj float64
	var k8, au, av, k9, dk, la, lb, dl, lc, AK, ld, AL, AM, aw, u, dm float64
	var v, AN, dn, AO, AP, AQ, w, o, bZ, AR, ax, ay, le, do, lf, az float64
	var lg, dp, lh, li, a1, lj, dq, lk, aA, aB, ll, dr, lm, ln, ds, lo float64
	var aC, lp, dt, lq, AS, AT, lr, aD, AU, AV, AW, ls, b0, lt, lu, lv float64
	var du, dv, dw, dx, aE, lw, dy, lx, aF, ly, dz, lz, lA, a2, lB, dA float64
	var lC, aG, aH, lD, dB, lE, lF, dC, lG, lH, dD, lI, lJ, Y, Z, AX float64
	var AY, AZ, lK, A0, A1, A2, A3, A4, lL, lM, aI, lN, dE, lO, aJ, lP float64
	var dF, lQ, dG, lR, aK, lS, dH, lT, A5, x, aL float64
	_, _, _, _ = mp, nR, og, pU
	lU = m.G0
	b = lU - 9936
	m.G0 = b
	if 33030144 <= uint32(b+5792) {
		goto E
	}
	lV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(lV-(b+5792)) < 131073 {
		goto E
	}
	Fn936(m, b+5792)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = c
	lX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if lX == 0 {
		goto ap
	}
	hf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = hf
	hg = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = hg
	rt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ru
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = hf
	Fn1172(m, b+5760, b+4208, b+4192, -1554927784)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if rv == 1 {
		dI = b + 5760
		goto aq
	}
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = rx
	Fn1034(m, b+7888, b+4176)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	dI = b + 7888
aq:
	am = *(*float64)(unsafe.Add(a, uint32(dI)))
	if base.F64_lt(base.F64_abs(am), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	dK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
as:
	hh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = hh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_s(dK | 32768)
	ry = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = hh
	Fn1564(m, b+5776, b+4160, 32888, b+4144, 1359728, 1)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if hi != 7 {
		goto at
	}
	z9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(z9) == 0 {
		goto m
	}
at:
	b1 = base.I32_wrap_i64(hi)
	if b1 != 33 {
		goto au
	}
	rB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = rC
	l8 = 0
	l9 = m.G0
	d = l9 - 48
	m.G0 = d
	dL = *(*int32)(unsafe.Add(a, _consts[94]))
	Aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	b2 = dL + base.I32_trunc_sat_f64_u(Aa)
	ma = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ma == l8 {
		goto av
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if mb != 0 {
		goto aw
	}
av:
	hj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hj
f:
	hl = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hl
	rD = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = rD
	dM = base.I32_wrap_i64(hl)
	if dM == 33 {
		goto ax
	}
	if dM != 6 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = 4665131079630323712
F:
	m.G0 = d + 48
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = rH
	md = Fn2628(m, b+4112, 7664, 6)
	a = m.M
	c8 = base.F64_convert_i32_s(md)
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = c8
	if base.F64_eq(c8, float64(0)) != 0 {
		goto m
	}
	rI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = rJ
	Fn2647(m, b+7888, b+4096, 31320, 1359800)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = hm
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = rK
	dN = base.I32_wrap_i64(hm)
	if dN != 33 {
		goto aA
	}
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = rM
	mf = 0
	mg = m.G0
	e = mg - 48
	m.G0 = e
	dO = *(*int32)(unsafe.Add(a, _consts[94]))
	Ac = *(*float64)(unsafe.Add(a, uint32(b+4080)))
	b3 = dO + base.I32_trunc_sat_f64_u(Ac)
	mh = *(*int32)(unsafe.Add(a, uint32(b3)))
	if mh == mf {
		goto aB
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if mi != 0 {
		goto aC
	}
aB:
	hn = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = hn
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = hn
g:
	hp = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hp
	rN = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = rN
	dP = base.I32_wrap_i64(hp)
	if dP == 33 {
		goto aD
	}
	if dP != 6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = 4665131079630323712
G:
	m.G0 = e + 48
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = rR
	mk = Fn2628(m, b+4064, 7648, 8)
	a = m.M
	c9 = base.F64_convert_i32_s(mk)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = c9
	if base.F64_eq(c9, float64(0)) != 0 {
		goto m
	}
	rS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = rT
	Fn2647(m, b+7888, b+4048, 87848, 1359872)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = cP
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = hq
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(l3))) = hq
	if base.I32_wrap_i64(cP) == 7 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = 4607182418800017408
aH:
	hr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = hr
	hs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = hs
	rU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = hs
	Fn109(m, b+7888, l1, b+4032, b+4016, b+4000, b+3984)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 37
	bW = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = bW
	Q = *(*int32)(unsafe.Add(a, _consts[94]))
	j = Q + l1
	ht = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2688)))
	Af = *(*float64)(unsafe.Add(a, uint32(j)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = Af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ht
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = r0
	Fn2647(m, b+5744, b+3968, 69816, 1364120)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hu
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = r1
	cQ = hu & 4294967295
	if cQ != 7 {
		goto aJ
	}
	Ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(Ag) == 0 {
		goto aK
	}
aJ:
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = r3
	Fn2647(m, b+7888, b+3952, 87808, 1364192)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aX
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = r4
	da = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if aX != 1 {
		goto aL
	}
	if base.F64_eq(da, float64(31)) != 0 {
		goto h
	}
	if base.F64_ne(da, float64(13)) != 0 {
		goto n
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = bW
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2704)))
	if qT != 7 {
		goto H
	}
	AY = *(*float64)(unsafe.Add(a, uint32(j)+2696))
	if base.I32_trunc_sat_f64_u(AY) != 0 {
		goto H
	}
	Fn155(m, b+7888, l1)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = yV
aM:
	if cQ == 0 {
		goto aN
	}
	kl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = kl
	km = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = km
	y9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = za
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kl
	Fn1172(m, b+5712, b+3024, b+3008, -1554927784)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	if zb == 1 {
		gW = b + 5712
		goto aO
	}
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = zd
	Fn1034(m, b+7872, b+2992)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	gW = b + 7872
aO:
	aI = *(*float64)(unsafe.Add(a, uint32(gW)))
	if base.F64_lt(base.F64_abs(aI), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	gY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
aQ:
	kn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = kn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = base.F64_convert_i32_s(gY & -257)
	ze = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = zg
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kn
	Fn1564(m, b+7888, b+2976, 32888, b+2960, 1364408, 1)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = zi
	ko = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = ko
	kp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = kp
	zj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = zk
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kp
	Fn1172(m, b+5696, b+2944, b+2928, -1554927784)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if zl == 1 {
		gZ = b + 5696
		goto aR
	}
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = zn
	Fn1034(m, b+7872, b+2912)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	gZ = b + 7872
aR:
	aJ = *(*float64)(unsafe.Add(a, uint32(gZ)))
	if base.F64_lt(base.F64_abs(aJ), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	g1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
aT:
	kq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = kq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = base.F64_convert_i32_s(g1 | 65536)
	zo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = zq
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kq
	Fn1564(m, b+7888, b+2896, 32888, b+2880, 1364480, 1)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = zw
	Fn1564(m, b+7888, b+2864, 88064, b+2848, 1364552, 1)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = zy
	dG = *(*float64)(unsafe.Add(a, uint32(j)+3368))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.I64_extend_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = dG
	lR = *(*float64)(unsafe.Add(a, uint32(l5)))
	kr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if kr != 1 {
		goto aU
	}
	if bM != 1 {
		goto c
	}
	if base.F64_ne(lR, dG) != 0 {
		goto c
	}
I:
	ks = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = ks
	kt = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = kt
	zD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = zE
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ks
	Fn1172(m, b+5632, b+2800, b+2784, -1554927784)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	if zF == 1 {
		g3 = b + 5632
		goto aV
	}
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = zH
	Fn1034(m, b+7888, b+2768)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	g3 = b + 7888
aV:
	aK = *(*float64)(unsafe.Add(a, uint32(g3)))
	if base.F64_lt(base.F64_abs(aK), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	g5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
aX:
	ku = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = ku
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_convert_i32_s(g5 | 16384)
	zI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = zK
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ku
	Fn1564(m, b+5648, b+2752, 32888, b+2736, 1364624, 1)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
b:
	aL = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 9936
	return
a:
	return
aY:
	Fn2536(m, 42, 67584)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	fF = 72
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[131]))))
	cx = by * 12
	bz = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[132])))
	o1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[133])))
	if uint32(o1) <= uint32(bz) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[132]))) = bz + fG
	o2 = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(o2+int32(uint32(bz)>>4)))) = uint8(fF)
	bA = bz
a0:
	bB = i + bA
	cW = 4647785184190529536
	*(*int64)(unsafe.Add(a, uint32(bB)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bA + 16
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = cW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = base.F64_convert_i32_u(bA)
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = O
	ja = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ja
	jb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cW
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = vL
	Fn830(m, b+7888, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = vP
	o5 = 2
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(fH<<1)+uint32(_consts[131]))))
	cy = fH * 12
	bC = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
	o6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[133])))
	if uint32(o6) <= uint32(bC) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132]))) = bC + fI
	o7 = *(*int32)(unsafe.Add(a, _consts[134]))
	o8 = 7
	*(*uint8)(unsafe.Add(a, uint32(o7+int32(uint32(bC)>>4)))) = uint8(o8)
	bD = bC
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = base.F64_convert_i32_u(bD)
	pa = 0
	pb = *(*int32)(unsafe.Add(a, _consts[94]))
	bE = pb + bD
	*(*uint16)(unsafe.Add(a, uint32(bE)+2)) = uint16(o5)
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(pa)
	*(*int64)(unsafe.Add(a, uint32(bE)+4)) = 65536
	fJ = bD + 16
	fK = 2147483647
	if uint32(fJ) < uint32(fK) {
		goto a3
	}
	fL = fK
a4:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = fL
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = vR
	AL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	bF = i + base.I32_trunc_sat_f64_u(AL)
	AM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*float64)(unsafe.Add(a, uint32(bF)+24)) = AM
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*uint8)(unsafe.Add(a, uint32(bF)+16)) = uint8(vS)
	pc = 1
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(pc)
	fM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	if fM != 0 {
		goto a5
	}
	pd = 0
	pe = m.G0
	G = pe - 32
	m.G0 = G
	pf = *(*int32)(unsafe.Add(a, _consts[94]))
	aU = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[233])))
	cz = Fn2607(m, aU, aU)
	a = m.M
	fN = aU << 3
	if fN == pd {
		goto a6
	}
	cA = *(*int32)(unsafe.Add(a, _consts[94]))
	pg = *(*int32)(unsafe.Add(a, uint32(cA+cz)+4))
	base.MemoryCopy(m, cA+pg, cA+109432, fN)
a6:
	if aU < 1 {
		goto a7
	}
	ph = 0
	pi = *(*int32)(unsafe.Add(a, _consts[94]))
	cB = 109432
	cC = ph
	cD = pi
a8:
	jc = *(*int64)(unsafe.Add(a, uint32(cD+cB)))
	if jc&-8796093022208 != -1618481116086272 {
		fO = cD
		goto a9
	}
	pj = Fn2616(m, base.I32_wrap_i64(jc))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = base.F64_convert_i32_u(pj)
	jd = 72
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = jd
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = jd
	vT = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = vT
	Fn2613(m, cz, cC, G)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, _consts[94]))
	fO = pk
a9:
	fP = cC + 1
	if aU != fP {
		cB = cB + 8
		cC = fP
		cD = fO
		goto a8
	}
a7:
	m.G0 = G + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = base.F64_convert_i32_u(cz)
	je = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = je
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = je
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = vW
	Fn1489(m, b+7888, b+1312, 1071296, b+1296)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
ba:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = P
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v0
	Fn1017(m, b+5536, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = v4
	Fn241(m, b+7888, l1, b+1216, b+1200)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = l
	aw = *(*float64)(unsafe.Add(a, uint32(f)+3384))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3392)))
	cX = base.I64_extend_i32_u(cE)
	if cE != 7 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = l
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aw
	jx = 7
bd:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jy
	Fn2647(m, b+7888, b+1072, 68536, 1480544)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	AN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = AN
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jA
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wu
	Fn1715(m, b+7888, b+1056, b+1040, b+1024)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = ww
	bK = b + 5712
	cY = jx
	dn = aw
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = l
	wx = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = wy
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 2
	f9 = 1
	AO = *(*float64)(unsafe.Add(a, uint32(f)+3352))
	ga = base.B2i32(pP != f9) | base.F64_ne(AO, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.F64_convert_i32_u(ga)
	if ga != f9 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = l
	pQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+3360)) = uint8(pQ)
	*(*int64)(unsafe.Add(a, uint32(f)+3352)) = 4611686018427387904
be:
	pR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pR != 7 {
		goto K
	}
	AP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(AP) != 0 {
		goto K
	}
	aL = float64(1)
	goto d
bf:
	Fn2536(m, 42, 67584)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn2536(m, 42, 67584)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2536(m, 42, 67584)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn2536(m, 42, 67584)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn2536(m, 42, 67584)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn2536(m, 42, 67584)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(am)&9223372036854775807 {
		dJ = 0
		goto bk
	}
	kH = float64(4.294967296e+09)
	c7 = base.F64_copysign(base.F64_sub(am, base.F64_mul(base.F64_trunc(base.F64_mul(am, float64(2.3283064365386963e-10))), kH)), am)
	if base.F64_lt(c7, float64(0)) != 0 {
		goto bl
	}
	kI = c7
bm:
	dJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kI))
bk:
	dK = dJ
	goto as
bl:
	kI = base.F64_add(c7, kH)
	goto bm
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 37
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = l
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	f = i + l1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2048)))
	dd = *(*float64)(unsafe.Add(a, uint32(f)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.I64_extend_i32_u(ch) & 255
	if 1 < uint32((ch+-1)&255) {
		goto bn
	}
	kP = float64(0)
	if base.F64_gt(dd, kP)|base.F64_lt(dd, kP) == 1 {
		goto L
	}
	goto o
au:
	c8 = base.F64_convert_i32_u(base.B2i32(2 < uint32(b1&-5)) & base.B2i32(b1&-129 != 67))
	goto az
aw:
	mc = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	S = *(*int64)(unsafe.Add(a, uint32(dL+mc)))
	if S == 0 {
		hk = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = hk
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = hk
		goto f
	}
	if !(18444492273895866367 < uint64(S)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
		goto f
	}
	if S&4398046511104 != 0 {
		Fn2517(m, d+32, S)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto f
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = 4665148671816368128
	goto F
ax:
	rE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = rF
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 195
	Ab = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Ab))
	goto F
aA:
	if dN == 6 {
		goto bo
	}
	kJ = float64(0)
bp:
	c9 = kJ
	goto aF
aC:
	mj = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	T = *(*int64)(unsafe.Add(a, uint32(dO+mj)))
	if T == 0 {
		ho = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ho
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ho
		goto g
	}
	if !(18444492273895866367 < uint64(T)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = T
		goto g
	}
	if T&4398046511104 != 0 {
		Fn2517(m, e+32, T)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto g
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = 4665148671816368128
	goto G
aD:
	rO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = rP
	Fn1316(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = 195
	Ad = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Ad))
	goto G
bo:
	kJ = float64(1)
	goto bp
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 2
	Ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	dQ = base.I32_trunc_sat_f64_u(Ae)
	if dQ != 0 {
		goto bq
	}
	kK = float64(0)
br:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = kK
	if dQ == 0 {
		goto aI
	}
	goto aH
bq:
	kK = float64(1)
	goto br
aK:
	tH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = tM
	Fn500(m, b+7888, l1, b+2528, b+2512, b+2496)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	Fn155(m, b+7888, l1)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto b
n:
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = cR
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = r6
	hv = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cR
	aM = b + 3936
	aa = b + 3920
	mq = m.G0
	y = mq - 32
	m.G0 = y
	hw = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if hw != cR {
		goto bs
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	Ah = *(*float64)(unsafe.Add(a, uint32(aM)))
	Ai = *(*float64)(unsafe.Add(a, uint32(aa)))
	a3 = base.B2i32(r7 == 1) & base.F64_eq(Ah, Ai)
p:
	m.G0 = y + 32
	if a3 != 0 {
		goto h
	}
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = cS
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = sd
	hx = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cS
	aN = b + 3904
	ab = b + 3888
	ms = m.G0
	z = ms - 32
	m.G0 = z
	hy = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if hy != cS {
		goto bt
	}
	se = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	Al = *(*float64)(unsafe.Add(a, uint32(aN)))
	Am = *(*float64)(unsafe.Add(a, uint32(ab)))
	a4 = base.B2i32(se == 1) & base.F64_eq(Al, Am)
q:
	m.G0 = z + 32
	if a4 != 0 {
		goto bu
	}
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = sk
	Fn2647(m, b+7888, b+3280, 87808, 1365776)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = sm
	dW = 72
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(dX<<1)+uint32(_consts[131]))))
	b4 = dX * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[132])))
	mv = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[133])))
	if uint32(mv) <= uint32(a5) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[132]))) = a5 + dY
	mw = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(mw+int32(uint32(a5)>>4)))) = uint8(dW)
	ac = a5
bw:
	a6 = Q + ac
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	hz = 4646360217120931840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hz
	hA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hz
	dZ = b + 3264
	q = *(*float64)(unsafe.Add(a, uint32(dZ)))
	hB = *(*int64)(unsafe.Add(a, uint32(dZ)+8))
	hC = hB + -1
	if 3 < uint64(hC) {
		goto r
	}
	switch base.I32_wrap_i64(hC) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bx
	}
	hD = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(hD) {
		goto by
	}
	hE = hD
bz:
	bP = hE
M:
	mA = 0
	mB = *(*int32)(unsafe.Add(a, _consts[94]))
	d3 = mB + ac
	*(*int32)(unsafe.Add(a, uint32(d3))) = 1
	if bP == 0 {
		goto bA
	}
	hG = bP
bB:
	*(*int64)(unsafe.Add(a, uint32(d3+mA)+16)) = hG
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = so
	d4 = b + 3248
	r = *(*float64)(unsafe.Add(a, uint32(d4)))
	hH = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	hI = hH + -1
	if 3 < uint64(hI) {
		goto s
	}
	switch base.I32_wrap_i64(hI) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bC
	}
	hJ = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(hJ) {
		goto bD
	}
	hK = hJ
bE:
	bQ = hK
N:
	mE = *(*int32)(unsafe.Add(a, _consts[94]))
	d8 = mE + ac
	*(*int32)(unsafe.Add(a, uint32(d8))) = 2
	if bQ == 0 {
		goto bF
	}
	hM = bQ
bG:
	*(*int64)(unsafe.Add(a, uint32(d8+8)+16)) = hM
	*(*int32)(unsafe.Add(a, uint32(a6))) = 2
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = I
	hN = 4646360217120931840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hN
	hO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(ac)
	hP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hP
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = sp
	Fn830(m, b+7888, b+3232, b+3216, b+3200, b+3184)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = hR
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = k
	Fn1017(m, b+4960, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sr
	Fn2534(m, b+3104)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dR = base.I32_trunc_sat_f64_u(da)
	mp = base.B2i32(base.I32_wrap_i64(aX) != 1)
	if base.I32_wrap_i64(aX) != 1 {
		goto bH
	}
	if dR == 31 {
		goto h
	}
bH:
	if base.I32_wrap_i64(aX) != 1 {
		goto n
	}
	if dR == 13 {
		goto h
	}
	goto n
bs:
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dT = base.I32_wrap_i64(hw)
	if dT&-129 != 67 {
		goto bI
	}
	if dS&-129 == 67 {
		r8 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = r8
		r9 = *(*int64)(unsafe.Add(a, uint32(aM)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = r9
		sa = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(y))) = sa
		sb = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = sb
		mr = Fn2629(m, y+16, y)
		a = m.M
		a3 = mr
		goto p
	}
bI:
	if dT != dS {
		a3 = 0
		goto p
	}
	Aj = *(*float64)(unsafe.Add(a, uint32(aM)))
	Ak = *(*float64)(unsafe.Add(a, uint32(aa)))
	a3 = base.B2i32(base.I32_trunc_sat_f64_u(Aj) == base.I32_trunc_sat_f64_u(Ak))
	goto p
bu:
	if cQ == 0 {
		goto bj
	}
	hS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = hS
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = st
	hT = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = hS
	Fn1172(m, b+5552, b+3872, b+3856, -1554927784)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if su == 1 {
		d9 = b + 5552
		goto bJ
	}
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = sw
	Fn1034(m, b+7872, b+3840)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	d9 = b + 7872
bJ:
	an = *(*float64)(unsafe.Add(a, uint32(d9)))
	if base.F64_lt(base.F64_abs(an), float64(9.223372036854776e+18)) == 0 {
		goto bK
	}
	eb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
bL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = base.F64_convert_i32_s(eb | 65536)
	hU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = hU
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = sy
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = hU
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = sz
	Fn1564(m, b+7888, b+3824, 32888, b+3808, 1365344, 1)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = sB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = 37
	Ap = *(*float64)(unsafe.Add(a, uint32(j)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = Ap
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(j)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = hV
	sC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	sD = *(*int64)(unsafe.Add(a, uint32(l5)))
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = sD
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = sC
	aO = b + 3792
	ad = b + 3776
	mL = m.G0
	A = mL - 32
	m.G0 = A
	hW = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if hW != 1 {
		goto bM
	}
	sF = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	Aq = *(*float64)(unsafe.Add(a, uint32(aO)))
	Ar = *(*float64)(unsafe.Add(a, uint32(ad)))
	a7 = base.B2i32(sF == 1) & base.F64_eq(Aq, Ar)
t:
	m.G0 = A + 32
	if a7 == 0 {
		goto bN
	}
	hX = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = hX
	hY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = hY
	sK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = sL
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = hY
	Fn1172(m, b+7888, b+3760, b+3744, -1554927784)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = hZ
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = sM
	if hZ == 1 {
		ee = b + 5552
		goto bO
	}
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = sO
	Fn1034(m, b+7872, b+3728)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	ee = b + 7872
bO:
	ao = *(*float64)(unsafe.Add(a, uint32(ee)))
	if base.F64_lt(base.F64_abs(ao), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	eg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
bQ:
	h0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = h0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_convert_i32_s(eg | 16384)
	sP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = h0
	Fn1564(m, b+7888, b+3712, 32888, b+3696, 1365416, 1)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto b
bt:
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dV = base.I32_wrap_i64(hy)
	if dV&-129 != 67 {
		goto bR
	}
	if dU&-129 == 67 {
		sf = *(*int64)(unsafe.Add(a, uint32(aN)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = sf
		sg = *(*int64)(unsafe.Add(a, uint32(aN)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = sg
		sh = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(z))) = sh
		si = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = si
		mt = Fn2629(m, z+16, z)
		a = m.M
		a4 = mt
		goto q
	}
bR:
	if dV != dU {
		a4 = 0
		goto q
	}
	An = *(*float64)(unsafe.Add(a, uint32(aN)))
	Ao = *(*float64)(unsafe.Add(a, uint32(ab)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(An) == base.I32_trunc_sat_f64_u(Ao))
	goto q
bv:
	mx = Fn2538(m, dY, dW)
	a = m.M
	ac = mx
	goto bw
r:
	bP = hB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto M
bx:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto r
	}
bS:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	d2 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bT:
	bP = base.I64_extend_i32_u(d2) | -2212217395085312
	goto M
by:
	hE = 9221120237041090560
	goto bz
O:
	my = 0
	d0 = Fn2516(m, my, 4)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, _consts[94]))
	b5 = d0 + mz
	hF = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = hF
	*(*int32)(unsafe.Add(a, uint32(b5))) = base.F64_lt(q, float64(0))
	if uint64(hF) < 4294967296 {
		goto bU
	}
	d1 = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = d1
	d2 = d0
	goto bT
bU:
	d1 = 1
	goto bV
bA:
	hG = -2243003720663040
	goto bB
s:
	bQ = hH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto N
bC:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto s
	}
bW:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	d7 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
bX:
	bQ = base.I64_extend_i32_u(d7) | -2212217395085312
	goto N
bD:
	hK = 9221120237041090560
	goto bE
P:
	mC = 0
	d5 = Fn2516(m, mC, 4)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, _consts[94]))
	b6 = d5 + mD
	hL = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(b6))) = base.F64_lt(r, float64(0))
	if uint64(hL) < 4294967296 {
		goto bY
	}
	d6 = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = d6
	d7 = d5
	goto bX
bY:
	d6 = 1
	goto bZ
bF:
	hM = -2243003720663040
	goto bG
bK:
	if 9218868437227405311 < base.I64_reinterpret_f64(an)&9223372036854775807 {
		ea = 0
		goto b0
	}
	kL = float64(4.294967296e+09)
	db = base.F64_copysign(base.F64_sub(an, base.F64_mul(base.F64_trunc(base.F64_mul(an, float64(2.3283064365386963e-10))), kL)), an)
	if base.F64_lt(db, float64(0)) != 0 {
		goto b1
	}
	kM = db
b2:
	ea = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kM))
b0:
	eb = ea
	goto bL
b1:
	kM = base.F64_add(db, kL)
	goto b2
bN:
	sS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = sT
	Fn2647(m, b+7888, b+3680, 87984, 1365488)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = h2
	h3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = h3
	h4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = h1
	aP = b + 3664
	ae = b + 3648
	mR = m.G0
	B = mR - 32
	m.G0 = B
	h5 = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	if h5 != 1 {
		goto b3
	}
	sU = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	Au = *(*float64)(unsafe.Add(a, uint32(aP)))
	Av = *(*float64)(unsafe.Add(a, uint32(ae)))
	a8 = base.B2i32(sU == 1) & base.F64_eq(Au, Av)
u:
	m.G0 = B + 32
	if a8 == 0 {
		goto b4
	}
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ej<<1)+uint32(_consts[131]))))
	b7 = ej * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132])))
	mT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[133])))
	if uint32(mT) <= uint32(a9) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132]))) = a9 + ek
	mU = *(*int32)(unsafe.Add(a, _consts[134]))
	mV = 72
	*(*uint8)(unsafe.Add(a, uint32(mU+int32(uint32(a9)>>4)))) = uint8(mV)
	af = a9
b6:
	mX = 0
	el = *(*int32)(unsafe.Add(a, _consts[94]))
	ba = el + af
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = mX
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 4
	em = af + 16
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	base.MemoryFill(m, el+em, int32(0), int32(32))
	sZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = s0
	en = b + 3632
	s = *(*float64)(unsafe.Add(a, uint32(en)))
	h6 = *(*int64)(unsafe.Add(a, uint32(en)+8))
	h7 = h6 + -1
	if 3 < uint64(h7) {
		goto v
	}
	switch base.I32_wrap_i64(h7) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto b7
	}
	h8 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(h8) {
		goto b8
	}
	h9 = h8
b9:
	bR = h9
Q:
	m0 = 0
	m1 = *(*int32)(unsafe.Add(a, _consts[94]))
	er = m1 + af
	*(*int32)(unsafe.Add(a, uint32(er))) = 1
	if bR == 0 {
		goto ca
	}
	ib = bR
cb:
	*(*int64)(unsafe.Add(a, uint32(er+m0)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(Q+af))) = 1
	ic = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = ic
	id = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = id
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = base.F64_convert_i32_u(af)
	ie = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ie
	ig = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = ig
	ih = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = id
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = s1
	Fn1402(m, b+5664, b+3616, b+3600, b+3584)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	m3 = 3
	es = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(es<<1)+uint32(_consts[131]))))
	b9 = es * 12
	bb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[132])))
	m4 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[133])))
	if uint32(m4) <= uint32(bb) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[132]))) = bb + et
	m5 = *(*int32)(unsafe.Add(a, _consts[134]))
	m6 = 7
	*(*uint8)(unsafe.Add(a, uint32(m5+int32(uint32(bb)>>4)))) = uint8(m6)
	bc = bb
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = base.F64_convert_i32_u(bc)
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, _consts[94]))
	bd = m9 + bc
	*(*uint16)(unsafe.Add(a, uint32(bd)+2)) = uint16(m3)
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(m8)
	*(*int64)(unsafe.Add(a, uint32(bd)+4)) = 65536
	eu = bc + 16
	ev = 2147483647
	if uint32(eu) < uint32(ev) {
		goto ce
	}
	ew = ev
cf:
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ew
	Ay = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	R = Q + base.I32_trunc_sat_f64_u(Ay)
	ii = 0
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = ii
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = ii
	na = 1799
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(na)
	Az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*float64)(unsafe.Add(a, uint32(R)+40)) = Az
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*uint8)(unsafe.Add(a, uint32(R)+18)) = uint8(s2)
	nb = 3
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(nb)
	ex = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[255])))
	if ex != 0 {
		goto cg
	}
	nc = 0
	nd = m.G0
	C = nd - 32
	m.G0 = C
	ne = *(*int32)(unsafe.Add(a, _consts[94]))
	aQ = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[256])))
	ca = Fn2607(m, aQ, aQ)
	a = m.M
	ey = aQ << 3
	if ey == nc {
		goto ch
	}
	cb = *(*int32)(unsafe.Add(a, _consts[94]))
	nf = *(*int32)(unsafe.Add(a, uint32(cb+ca)+4))
	base.MemoryCopy(m, cb+nf, cb+109232, ey)
ch:
	if aQ < 1 {
		goto ci
	}
	ng = 0
	nh = *(*int32)(unsafe.Add(a, _consts[94]))
	cc = 109232
	cd = ng
	ce = nh
cj:
	ij = *(*int64)(unsafe.Add(a, uint32(ce+cc)))
	if ij&-8796093022208 != -1618481116086272 {
		ez = ce
		goto ck
	}
	ni = Fn2616(m, base.I32_wrap_i64(ij))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = base.F64_convert_i32_u(ni)
	ik = 72
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ik
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ik
	s3 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = s3
	Fn2613(m, ca, cd, C)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, _consts[94]))
	ez = nj
ck:
	eA = cd + 1
	if aQ != eA {
		cc = cc + 8
		cd = eA
		ce = ez
		goto cj
	}
ci:
	m.G0 = C + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(ca)
	il = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = il
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = s6
	Fn1489(m, b+7888, b+3568, 1070936, b+3552)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
cl:
	s7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ta
	Fn1564(m, b+5632, b+3536, 87984, b+3520, 1365560, 1)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	bh = b + 5632
R:
	tz = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = tG
	Fn500(m, b+7888, l1, b+3328, b+3312, b+3296)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto b
bM:
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ed = base.I32_wrap_i64(hW)
	if ed&-129 != 67 {
		goto cm
	}
	if ec&-129 == 67 {
		sG = *(*int64)(unsafe.Add(a, uint32(aO)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = sG
		sH = *(*int64)(unsafe.Add(a, uint32(aO)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = sH
		sI = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(A))) = sI
		sJ = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = sJ
		mM = Fn2629(m, A+16, A)
		a = m.M
		a7 = mM
		goto t
	}
cm:
	if ed != ec {
		a7 = 0
		goto t
	}
	As = *(*float64)(unsafe.Add(a, uint32(aO)))
	At = *(*float64)(unsafe.Add(a, uint32(ad)))
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(As) == base.I32_trunc_sat_f64_u(At))
	goto t
bP:
	if 9218868437227405311 < base.I64_reinterpret_f64(ao)&9223372036854775807 {
		ef = 0
		goto cn
	}
	kN = float64(4.294967296e+09)
	dc = base.F64_copysign(base.F64_sub(ao, base.F64_mul(base.F64_trunc(base.F64_mul(ao, float64(2.3283064365386963e-10))), kN)), ao)
	if base.F64_lt(dc, float64(0)) != 0 {
		goto co
	}
	kO = dc
cp:
	ef = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kO))
cn:
	eg = ef
	goto bQ
co:
	kO = base.F64_add(dc, kN)
	goto cp
b4:
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = tc
	Fn2647(m, b+5680, b+3504, 98528, 1365632)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	im = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = im
	in = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = in
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = im
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = te
	aR = b + 3488
	ag = b + 3472
	nn = m.G0
	D = nn - 32
	m.G0 = D
	io = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if io != 1 {
		goto cq
	}
	tf = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	AA = *(*float64)(unsafe.Add(a, uint32(aR)))
	AB = *(*float64)(unsafe.Add(a, uint32(ag)))
	be = base.B2i32(tf == 1) & base.F64_eq(AA, AB)
w:
	m.G0 = D + 32
	if be == 0 {
		goto cr
	}
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = tl
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD<<1)+uint32(_consts[131]))))
	cf = eD * 12
	bf = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132])))
	np = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[133])))
	if uint32(np) <= uint32(bf) {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132]))) = bf + eE
	nq = *(*int32)(unsafe.Add(a, _consts[134]))
	nr = 72
	*(*uint8)(unsafe.Add(a, uint32(nq+int32(uint32(bf)>>4)))) = uint8(nr)
	ah = bf
ct:
	nt = 0
	eF = *(*int32)(unsafe.Add(a, _consts[94]))
	bg = eF + ah
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = nt
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 4
	eG = ah + 16
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	base.MemoryFill(m, eF+eG, int32(0), int32(32))
	tm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = tn
	eH = b + 3456
	t = *(*float64)(unsafe.Add(a, uint32(eH)))
	ip = *(*int64)(unsafe.Add(a, uint32(eH)+8))
	iq = ip + -1
	if 3 < uint64(iq) {
		goto x
	}
	switch base.I32_wrap_i64(iq) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cu
	}
	ir = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(ir) {
		goto cv
	}
	is = ir
cw:
	bS = is
S:
	nw = 0
	nx = *(*int32)(unsafe.Add(a, _consts[94]))
	eL = nx + ah
	*(*int32)(unsafe.Add(a, uint32(eL))) = 1
	if bS == 0 {
		goto cx
	}
	iu = bS
cy:
	*(*int64)(unsafe.Add(a, uint32(eL+nw)+16)) = iu
	*(*int32)(unsafe.Add(a, uint32(Q+ah))) = 1
	iv = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = iv
	iw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = iw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = base.F64_convert_i32_u(ah)
	ix = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = ix
	iy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iy
	iz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = iw
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = to
	Fn1402(m, b+5616, b+3440, b+3424, b+3408)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	if nz == 0 {
		goto bi
	}
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ts
	Fn1564(m, b+5600, b+3392, 98528, b+3376, 1365704, 1)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = tu
	bh = b + 5664
	goto R
b3:
	eh = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ei = base.I32_wrap_i64(h5)
	if ei&-129 != 67 {
		goto cz
	}
	if eh&-129 == 67 {
		sV = *(*int64)(unsafe.Add(a, uint32(aP)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = sV
		sW = *(*int64)(unsafe.Add(a, uint32(aP)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = sW
		sX = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(B))) = sX
		sY = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = sY
		mS = Fn2629(m, B+16, B)
		a = m.M
		a8 = mS
		goto u
	}
cz:
	if ei != eh {
		a8 = 0
		goto u
	}
	Aw = *(*float64)(unsafe.Add(a, uint32(aP)))
	Ax = *(*float64)(unsafe.Add(a, uint32(ae)))
	a8 = base.B2i32(base.I32_trunc_sat_f64_u(Aw) == base.I32_trunc_sat_f64_u(Ax))
	goto u
b5:
	mW = Fn2538(m, ek, 72)
	a = m.M
	af = mW
	goto b6
v:
	bR = h6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto Q
b7:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cA
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto v
	}
cA:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	eq = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cB:
	bR = base.I64_extend_i32_u(eq) | -2212217395085312
	goto Q
b8:
	h9 = 9221120237041090560
	goto b9
T:
	mY = 0
	eo = Fn2516(m, mY, 4)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, _consts[94]))
	b8 = eo + mZ
	ia = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(b8))) = base.F64_lt(s, float64(0))
	if uint64(ia) < 4294967296 {
		goto cC
	}
	ep = 2
cD:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = ep
	eq = eo
	goto cB
cC:
	ep = 1
	goto cD
ca:
	ib = -2243003720663040
	goto cb
cc:
	m7 = Fn2538(m, et, 7)
	a = m.M
	bc = m7
	goto cd
ce:
	ew = eu
	goto cf
cg:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(ex)
	goto cl
cr:
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ty
	Fn1740(m, b+5664, b+3360, b+3344)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	bh = b + 5664
	goto R
cq:
	eB = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eC = base.I32_wrap_i64(io)
	if eC&-129 != 67 {
		goto cE
	}
	if eB&-129 == 67 {
		tg = *(*int64)(unsafe.Add(a, uint32(aR)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = tg
		th = *(*int64)(unsafe.Add(a, uint32(aR)))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = th
		ti = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(D))) = ti
		tj = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = tj
		no = Fn2629(m, D+16, D)
		a = m.M
		be = no
		goto w
	}
cE:
	if eC != eB {
		be = 0
		goto w
	}
	AC = *(*float64)(unsafe.Add(a, uint32(aR)))
	AD = *(*float64)(unsafe.Add(a, uint32(ag)))
	be = base.B2i32(base.I32_trunc_sat_f64_u(AC) == base.I32_trunc_sat_f64_u(AD))
	goto w
cs:
	ns = Fn2538(m, eE, 72)
	a = m.M
	ah = ns
	goto ct
x:
	bS = ip<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto S
cu:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto x
	}
cF:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	eK = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cG:
	bS = base.I64_extend_i32_u(eK) | -2212217395085312
	goto S
cv:
	is = 9221120237041090560
	goto cw
U:
	nu = 0
	eI = Fn2516(m, nu, 4)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, _consts[94]))
	cg = eI + nv
	it = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = it
	*(*int32)(unsafe.Add(a, uint32(cg))) = base.F64_lt(t, float64(0))
	if uint64(it) < 4294967296 {
		goto cH
	}
	eJ = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = eJ
	eK = eI
	goto cG
cH:
	eJ = 1
	goto cI
cx:
	iu = -2243003720663040
	goto cy
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = l
	iA = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2688)))
	AE = *(*float64)(unsafe.Add(a, uint32(f)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = AE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iA
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = tP
	Fn2647(m, b+7888, b+2464, 69816, 1365848)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = cT
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = iB
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(l3))) = iB
	iC = cT & 4294967295
	if iC != 7 {
		goto cJ
	}
	AF = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(AF) == 0 {
		goto cK
	}
cJ:
	ci = base.I32_wrap_i64(iC)
	if ci != 9 {
		goto cL
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = tR
	Fn1132(m, b+5696, b+2432)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
cM:
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if tW == 1 {
		eM = b + 5696
		goto cN
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = tY
	Fn1034(m, b+7888, b+2416)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	eM = b + 7888
cN:
	ap = *(*float64)(unsafe.Add(a, uint32(eM)))
	if base.F64_lt(base.F64_abs(ap), float64(9.223372036854776e+18)) == 0 {
		goto cO
	}
	eO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
cP:
	if eO&65536 != 0 {
		goto cQ
	}
	if ci == 0 {
		goto bh
	}
	iD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = iD
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = t0
	iE = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iD
	Fn1172(m, b+5552, b+2400, b+2384, -1554927784)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if t1 == 1 {
		eP = b + 5552
		goto cR
	}
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = t3
	Fn1034(m, b+7888, b+2368)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	eP = b + 7888
cR:
	aq = *(*float64)(unsafe.Add(a, uint32(eP)))
	if base.F64_lt(base.F64_abs(aq), float64(9.223372036854776e+18)) == 0 {
		goto cS
	}
	eR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
cT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_s(eR | 256)
	iF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = iF
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iF
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = t6
	Fn1564(m, b+5664, b+2352, 32888, b+2336, 1365992, 1)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
cU:
	iG = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = iG
	iH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = iH
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iH
	Fn1172(m, b+7888, b+2320, b+2304, -1554927784)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = iI
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = t9
	if iI == 1 {
		eS = b + 5552
		goto cV
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ub
	Fn1034(m, b+7872, b+2288)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	eS = b + 7872
cV:
	ar = *(*float64)(unsafe.Add(a, uint32(eS)))
	if base.F64_lt(base.F64_abs(ar), float64(9.223372036854776e+18)) == 0 {
		goto cW
	}
	eU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
cX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_s(eU | 65536)
	iJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = iJ
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iJ
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ue
	Fn1564(m, b+7888, b+2272, 32888, b+2256, 1366064, 1)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = uk
	Fn1564(m, b+5648, b+2240, 88064, b+2224, 1366136, 1)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = 37
	aY = *(*float64)(unsafe.Add(a, uint32(f)+1944))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.I64_extend_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = aY
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	iK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if iK != 1 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = 2
	eV = base.B2i32(bi != 1) | base.F64_ne(bX, aY)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = base.F64_convert_i32_u(eV)
	if eV != 0 {
		goto i
	}
	goto b
bn:
	if ch&255 == 0 {
		goto o
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = tO
	nF = Fn2522(m, b+2480)
	a = m.M
	if nF == 0 {
		goto o
	}
	goto L
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 37
	aZ = *(*float64)(unsafe.Add(a, uint32(f)+1944))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.I64_extend_i32_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = aZ
	bY = *(*float64)(unsafe.Add(a, uint32(l5)))
	iS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if iS != 1 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = 2
	fa = base.B2i32(bq != 1) | base.F64_ne(bY, aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = base.F64_convert_i32_u(fa)
	if fa != 0 {
		goto j
	}
y:
	u1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = u2
	Fn2647(m, b+7888, b+1728, 69816, 1366208)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iY
	Fn2647(m, b+5648, b+1712, 87848, 1366280)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = i0
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = u3
	if base.I32_wrap_i64(i0) == 0 {
		goto bf
	}
	i1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = i1
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = u5
	i2 = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i1
	Fn1172(m, b+5552, b+1696, b+1680, -1554927784)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if u6 == 1 {
		fp = b + 5552
		goto c0
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = u8
	Fn1034(m, b+7872, b+1664)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	fp = b + 7872
c0:
	as = *(*float64)(unsafe.Add(a, uint32(fp)))
	if base.F64_lt(base.F64_abs(as), float64(9.223372036854776e+18)) == 0 {
		goto c1
	}
	fr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_convert_i32_s(fr | 65536)
	i3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = i3
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = va
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i3
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = vb
	Fn1564(m, b+7888, b+1648, 32888, b+1632, 1366352, 1)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = ve
	i4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = i4
	if i4 == 1 {
		fs = b + 5616
		goto c3
	}
	vf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = vg
	Fn1034(m, b+7888, b+1616)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	fs = b + 7888
c3:
	at = *(*float64)(unsafe.Add(a, uint32(fs)))
	if base.F64_lt(base.F64_abs(at), float64(9.223372036854776e+18)) == 0 {
		goto c4
	}
	fu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
c5:
	vh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = vi
	Fn1034(m, b+7872, b+1600)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	a0 = base.F64_neg(k6)
	if base.F64_lt(base.F64_abs(k6), float64(9.223372036854776e+18)) == 0 {
		goto c6
	}
	fw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
c7:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	fx = fw & fu
	au = base.F64_convert_i32_s(fx)
	*(*float64)(unsafe.Add(a, uint32(l6))) = au
	i5 = 4680788125209853952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i5
	i6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i6
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = vk
	Fn1172(m, b+7888, b+1584, b+1568, -1595575382)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = i7
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = vl
	if i7 == 1 {
		fy = b + 5552
		goto c8
	}
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = vn
	Fn1034(m, b+7888, b+1552)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	fy = b + 7888
c8:
	av = *(*float64)(unsafe.Add(a, uint32(fy)))
	if base.F64_lt(base.F64_abs(av), float64(9.223372036854776e+18)) == 0 {
		goto c9
	}
	fA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
da:
	if base.F64_lt(base.F64_abs(au), float64(9.223372036854776e+18)) != 0 {
		fC = fx
		goto db
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		fB = 0
		goto dc
	}
	lb = float64(4.294967296e+09)
	dl = base.F64_copysign(base.F64_sub(au, base.F64_mul(base.F64_trunc(base.F64_mul(au, float64(2.3283064365386963e-10))), lb)), au)
	if base.F64_lt(dl, float64(0)) != 0 {
		goto dd
	}
	lc = dl
de:
	fB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lc))
dc:
	fC = fB
db:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = base.F64_convert_i32_s(fC | fA)
	i8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = i8
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = vp
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = i8
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = vq
	Fn1564(m, b+5600, b+1536, 88064, b+1520, 1366424, 1)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = vu
	Fn241(m, b+7888, l1, b+1504, b+1488)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = vy
	Fn2647(m, b+5584, b+1472, 87880, 1366496)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = vE
	Fn759(m, b+7888, l1, b+1456, b+1440, b+1424)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = vK
	Fn579(m, b+7888, b+1408, b+1392)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = l
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = 2
	fD = 1
	AK = *(*float64)(unsafe.Add(a, uint32(f)+3352))
	fE = base.B2i32(oT != fD) | base.F64_ne(AK, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = base.F64_convert_i32_u(fE)
	ld = float64(0)
	if fE != fD {
		aL = ld
		goto d
	}
	oU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+3360)) = uint8(oU)
	i9 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(f)+3352)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = i9
	aL = ld
	goto d
cL:
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = tT
	Fn2647(m, b+7888, b+2448, 32888, 1365920)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = tV
	goto cM
cO:
	if 9218868437227405311 < base.I64_reinterpret_f64(ap)&9223372036854775807 {
		eN = 0
		goto df
	}
	kQ = float64(4.294967296e+09)
	de = base.F64_copysign(base.F64_sub(ap, base.F64_mul(base.F64_trunc(base.F64_mul(ap, float64(2.3283064365386963e-10))), kQ)), ap)
	if base.F64_lt(de, float64(0)) != 0 {
		goto dg
	}
	kR = de
dh:
	eN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kR))
df:
	eO = eN
	goto cP
dg:
	kR = base.F64_add(de, kQ)
	goto dh
cQ:
	if ci == 0 {
		goto bg
	}
	goto cU
cS:
	if 9218868437227405311 < base.I64_reinterpret_f64(aq)&9223372036854775807 {
		eQ = 0
		goto di
	}
	kS = float64(4.294967296e+09)
	df = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), kS)), aq)
	if base.F64_lt(df, float64(0)) != 0 {
		goto dj
	}
	kT = df
dk:
	eQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kT))
di:
	eR = eQ
	goto cT
dj:
	kT = base.F64_add(df, kS)
	goto dk
cW:
	if 9218868437227405311 < base.I64_reinterpret_f64(ar)&9223372036854775807 {
		eT = 0
		goto dl
	}
	kU = float64(4.294967296e+09)
	dg = base.F64_copysign(base.F64_sub(ar, base.F64_mul(base.F64_trunc(base.F64_mul(ar, float64(2.3283064365386963e-10))), kU)), ar)
	if base.F64_lt(dg, float64(0)) != 0 {
		goto dm
	}
	kV = dg
dn:
	eT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(kV))
dl:
	eU = eT
	goto cX
dm:
	kV = base.F64_add(dg, kU)
	goto dn
i:
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	eZ = 72
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eY<<1)+uint32(_consts[131]))))
	cj = eY * 12
	bj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132])))
	nS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[133])))
	if uint32(nS) <= uint32(bj) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132]))) = bj + e0
	nT = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(nT+int32(uint32(bj)>>4)))) = uint8(eZ)
	bk = bj
dp:
	bl = i + bk
	cU = 4646131518702354432
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bk + 16
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(bk)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = J
	iL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = iL
	iM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cU
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = up
	Fn830(m, b+5600, b+2176, b+2160, b+2144, b+2128)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	uq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = ur
	nW = 2
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(e1<<1)+uint32(_consts[131]))))
	ck = e1 * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[132])))
	nX = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[133])))
	if uint32(nX) <= uint32(bm) {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[132]))) = bm + e2
	nY = *(*int32)(unsafe.Add(a, _consts[134]))
	nZ = 7
	*(*uint8)(unsafe.Add(a, uint32(nY+int32(uint32(bm)>>4)))) = uint8(nZ)
	bn = bm
dr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = base.F64_convert_i32_u(bn)
	n1 = 0
	n2 = *(*int32)(unsafe.Add(a, _consts[94]))
	bo = n2 + bn
	*(*uint16)(unsafe.Add(a, uint32(bo)+2)) = uint16(nW)
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(n1)
	*(*int64)(unsafe.Add(a, uint32(bo)+4)) = 65536
	e3 = bn + 16
	e4 = 2147483647
	if uint32(e3) < uint32(e4) {
		goto ds
	}
	e5 = e4
dt:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = e5
	AG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	bp = i + base.I32_trunc_sat_f64_u(AG)
	AH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*float64)(unsafe.Add(a, uint32(bp)+24)) = AH
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*uint8)(unsafe.Add(a, uint32(bp)+16)) = uint8(us)
	n3 = 1
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(n3)
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	if e6 != 0 {
		goto du
	}
	n4 = 0
	n5 = m.G0
	E = n5 - 32
	m.G0 = E
	n6 = *(*int32)(unsafe.Add(a, _consts[94]))
	aS = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[259])))
	cl = Fn2607(m, aS, aS)
	a = m.M
	e7 = aS << 3
	if e7 == n4 {
		goto dv
	}
	cm = *(*int32)(unsafe.Add(a, _consts[94]))
	n7 = *(*int32)(unsafe.Add(a, uint32(cm+cl)+4))
	base.MemoryCopy(m, cm+n7, cm+109272, e7)
dv:
	if aS < 1 {
		goto dw
	}
	n8 = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[94]))
	cn = 109272
	co = n8
	cp = n9
dx:
	iN = *(*int64)(unsafe.Add(a, uint32(cp+cn)))
	if iN&-8796093022208 != -1618481116086272 {
		e8 = cp
		goto dy
	}
	oa = Fn2616(m, base.I32_wrap_i64(iN))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = base.F64_convert_i32_u(oa)
	iO = 72
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = iO
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = iO
	ut = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = ut
	Fn2613(m, cl, co, E)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, _consts[94]))
	e8 = ob
dy:
	e9 = co + 1
	if aS != e9 {
		cn = cn + 8
		co = e9
		cp = e8
		goto dx
	}
dw:
	m.G0 = E + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.F64_convert_i32_u(cl)
	iP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iP
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = uw
	Fn1489(m, b+7888, b+2112, 1071008, b+2096)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
dz:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = K
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = uA
	Fn1017(m, l2, b+2080, b+2064, b+2048, b+2032)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = uE
	Fn241(m, b+7888, l1, b+2016, b+2000)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iQ
	Fn735(m, b+5616, l1, b+1984)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	goto b
cY:
	eW = base.I32_wrap_i64(iK)
	if eW&-129 != 67 {
		goto dA
	}
	if bi&127 == 67 {
		goto dB
	}
dA:
	if eW == bi {
		goto dC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 4607182418800017408
	goto i
dB:
	ul = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = uo
	eX = Fn2629(m, b+2208, b+2192)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = 2
	kY = float64(0)
	if eX != 0 {
		goto dD
	}
	kZ = float64(1)
dE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = kZ
	if eX != 0 {
		aL = kY
		goto d
	}
	goto i
dC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = 2
	kW = float64(0)
	nR = base.B2i32(base.I32_trunc_sat_f64_u(bX) != base.I32_trunc_sat_f64_u(aY))
	if base.I32_trunc_sat_f64_u(bX) != base.I32_trunc_sat_f64_u(aY) {
		goto dF
	}
	kX = kW
dG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = kX
	if base.I32_trunc_sat_f64_u(bX) != base.I32_trunc_sat_f64_u(aY) {
		goto i
	}
	aL = kW
	goto d
dF:
	kX = float64(1)
	goto dG
dD:
	kZ = kY
	goto dE
do:
	nU = Fn2538(m, e0, eZ)
	a = m.M
	bk = nU
	goto dp
dq:
	n0 = Fn2538(m, e2, 7)
	a = m.M
	bn = n0
	goto dr
ds:
	e5 = e3
	goto dt
du:
	*(*uint16)(unsafe.Add(a, uint32(bp)+6)) = uint16(e6)
	goto dz
j:
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	fe = 72
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(fd<<1)+uint32(_consts[131]))))
	cq = fd * 12
	br = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[132])))
	oh = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[133])))
	if uint32(oh) <= uint32(br) {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[132]))) = br + ff
	oi = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(oi+int32(uint32(br)>>4)))) = uint8(fe)
	bs = br
dI:
	bt = i + bs
	cV = 4646149110888398848
	*(*int64)(unsafe.Add(a, uint32(bt)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bs + 16
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = cV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.F64_convert_i32_u(bs)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = L
	iT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = iT
	iU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cV
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = uJ
	Fn830(m, b+5664, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	uK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = uL
	ol = 2
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(fg<<1)+uint32(_consts[131]))))
	cr = fg * 12
	bu = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[132])))
	om = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[133])))
	if uint32(om) <= uint32(bu) {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[132]))) = bu + fh
	on = *(*int32)(unsafe.Add(a, _consts[134]))
	oo = 7
	*(*uint8)(unsafe.Add(a, uint32(on+int32(uint32(bu)>>4)))) = uint8(oo)
	bv = bu
dK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = base.F64_convert_i32_u(bv)
	oq = 0
	or = *(*int32)(unsafe.Add(a, _consts[94]))
	bw = or + bv
	*(*uint16)(unsafe.Add(a, uint32(bw)+2)) = uint16(ol)
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(oq)
	*(*int64)(unsafe.Add(a, uint32(bw)+4)) = 65536
	fi = bv + 16
	fj = 2147483647
	if uint32(fi) < uint32(fj) {
		goto dL
	}
	fk = fj
dM:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = fk
	AI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	bx = i + base.I32_trunc_sat_f64_u(AI)
	AJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*float64)(unsafe.Add(a, uint32(bx)+24)) = AJ
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*uint8)(unsafe.Add(a, uint32(bx)+16)) = uint8(uM)
	os = 1
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(os)
	fl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	if fl != 0 {
		goto dN
	}
	ot = 0
	ou = m.G0
	F = ou - 32
	m.G0 = F
	ov = *(*int32)(unsafe.Add(a, _consts[94]))
	aT = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[261])))
	cs = Fn2607(m, aT, aT)
	a = m.M
	fm = aT << 3
	if fm == ot {
		goto dO
	}
	ct = *(*int32)(unsafe.Add(a, _consts[94]))
	ow = *(*int32)(unsafe.Add(a, uint32(ct+cs)+4))
	base.MemoryCopy(m, ct+ow, ct+109296, fm)
dO:
	if aT < 1 {
		goto dP
	}
	ox = 0
	oy = *(*int32)(unsafe.Add(a, _consts[94]))
	cu = 109296
	cv = ox
	cw = oy
dQ:
	iV = *(*int64)(unsafe.Add(a, uint32(cw+cu)))
	if iV&-8796093022208 != -1618481116086272 {
		fn = cw
		goto dR
	}
	oz = Fn2616(m, base.I32_wrap_i64(iV))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(F)+16)) = base.F64_convert_i32_u(oz)
	iW = 72
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = iW
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = iW
	uN = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = uN
	Fn2613(m, cs, cv, F)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, _consts[94]))
	fn = oA
dR:
	fo = cv + 1
	if aT != fo {
		cu = cu + 8
		cv = fo
		cw = fn
		goto dQ
	}
dP:
	m.G0 = F + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(cs)
	iX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iX
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = uQ
	Fn1489(m, b+7888, b+1872, 1071080, b+1856)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
dS:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = N
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = uU
	Fn1017(m, l3, b+1840, b+1824, b+1808, b+1792)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	uV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = uY
	Fn241(m, b+5616, l1, b+1776, b+1760)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = u0
	Fn735(m, b+5680, l1, b+1744)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto y
cZ:
	fb = base.I32_wrap_i64(iS)
	if fb&-129 != 67 {
		goto dT
	}
	if bq&127 == 67 {
		goto dU
	}
dT:
	if fb == bq {
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 4607182418800017408
	goto j
dU:
	uF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = uI
	fc = Fn2629(m, b+1968, b+1952)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = 2
	if fc != 0 {
		goto dW
	}
	k1 = float64(1)
dX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = k1
	if fc != 0 {
		goto y
	}
	goto j
dV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = 2
	og = base.B2i32(base.I32_trunc_sat_f64_u(bY) != base.I32_trunc_sat_f64_u(aZ))
	if base.I32_trunc_sat_f64_u(bY) != base.I32_trunc_sat_f64_u(aZ) {
		goto dY
	}
	k0 = float64(0)
dZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = k0
	if base.I32_trunc_sat_f64_u(bY) != base.I32_trunc_sat_f64_u(aZ) {
		goto j
	}
	goto y
dY:
	k0 = float64(1)
	goto dZ
dW:
	k1 = float64(0)
	goto dX
dH:
	oj = Fn2538(m, ff, fe)
	a = m.M
	bs = oj
	goto dI
dJ:
	op = Fn2538(m, fh, 7)
	a = m.M
	bv = op
	goto dK
dL:
	fk = fi
	goto dM
dN:
	*(*uint16)(unsafe.Add(a, uint32(bx)+6)) = uint16(fl)
	goto dS
c1:
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		fq = 0
		goto d0
	}
	k2 = float64(4.294967296e+09)
	dh = base.F64_copysign(base.F64_sub(as, base.F64_mul(base.F64_trunc(base.F64_mul(as, float64(2.3283064365386963e-10))), k2)), as)
	if base.F64_lt(dh, float64(0)) != 0 {
		goto d1
	}
	k3 = dh
d2:
	fq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k3))
d0:
	fr = fq
	goto c2
d1:
	k3 = base.F64_add(dh, k2)
	goto d2
c4:
	if 9218868437227405311 < base.I64_reinterpret_f64(at)&9223372036854775807 {
		ft = 0
		goto d3
	}
	k4 = float64(4.294967296e+09)
	di = base.F64_copysign(base.F64_sub(at, base.F64_mul(base.F64_trunc(base.F64_mul(at, float64(2.3283064365386963e-10))), k4)), at)
	if base.F64_lt(di, float64(0)) != 0 {
		goto d4
	}
	k5 = di
d5:
	ft = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k5))
d3:
	fu = ft
	goto c5
d4:
	k5 = base.F64_add(di, k4)
	goto d5
c6:
	if 9218868437227405311 < base.I64_reinterpret_f64(a0)&9223372036854775807 {
		fv = 0
		goto d6
	}
	k7 = float64(4.294967296e+09)
	dj = base.F64_copysign(base.F64_sub(a0, base.F64_mul(base.F64_trunc(base.F64_mul(a0, float64(2.3283064365386963e-10))), k7)), a0)
	if base.F64_lt(dj, float64(0)) != 0 {
		goto d7
	}
	k8 = dj
d8:
	fv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k8))
d6:
	fw = fv
	goto c7
d7:
	k8 = base.F64_add(dj, k7)
	goto d8
c9:
	if 9218868437227405311 < base.I64_reinterpret_f64(av)&9223372036854775807 {
		fz = 0
		goto d9
	}
	k9 = float64(4.294967296e+09)
	dk = base.F64_copysign(base.F64_sub(av, base.F64_mul(base.F64_trunc(base.F64_mul(av, float64(2.3283064365386963e-10))), k9)), av)
	if base.F64_lt(dk, float64(0)) != 0 {
		goto ea
	}
	la = dk
eb:
	fz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(la))
d9:
	fA = fz
	goto da
ea:
	la = base.F64_add(dk, k9)
	goto eb
dd:
	lc = base.F64_add(dl, lb)
	goto de
aZ:
	o3 = Fn2538(m, fG, fF)
	a = m.M
	bA = o3
	goto a0
a1:
	o9 = Fn2538(m, fI, 7)
	a = m.M
	bD = o9
	goto a2
a3:
	fL = fJ
	goto a4
a5:
	*(*uint16)(unsafe.Add(a, uint32(bF)+6)) = uint16(fM)
	goto ba
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aw
	if cE != 72 {
		jx = cX
		goto bd
	}
	pC = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(aw))+12))
	if pC == 0 {
		goto ec
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jm
	Fn2647(m, b+5664, b+1184, 68536, 1367864)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jo
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = we
	Fn1715(m, b+7888, b+1168, b+1152, b+1136)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wg
ed:
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = wp
	bK = b + 5712
	cY = 72
	dn = aw
	goto J
bc:
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(fQ<<1)+uint32(_consts[131]))))
	cF = fQ * 12
	bG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[132])))
	po = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[133])))
	if uint32(po) <= uint32(bG) {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[132]))) = bG + fR
	pp = *(*int32)(unsafe.Add(a, _consts[134]))
	pq = 72
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(bG)>>4)))) = uint8(pq)
	ai = bG
ef:
	ps = 0
	fS = *(*int32)(unsafe.Add(a, _consts[94]))
	bH = fS + ai
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = ps
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = 4
	fT = ai + 16
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	base.MemoryFill(m, fS+fT, int32(0), int32(32))
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v8
	fU = b + 1008
	u = *(*float64)(unsafe.Add(a, uint32(fU)))
	jf = *(*int64)(unsafe.Add(a, uint32(fU)+8))
	jg = jf + -1
	if 3 < uint64(jg) {
		goto z
	}
	switch base.I32_wrap_i64(jg) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto eg
	}
	jh = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(jh) {
		goto eh
	}
	ji = jh
ei:
	bT = ji
V:
	pv = 0
	pw = *(*int32)(unsafe.Add(a, _consts[94]))
	fY = pw + ai
	*(*int32)(unsafe.Add(a, uint32(fY))) = 1
	if bT == 0 {
		goto ej
	}
	jk = bT
ek:
	*(*int64)(unsafe.Add(a, uint32(fY+pv)+16)) = jk
	*(*int32)(unsafe.Add(a, uint32(i+ai))) = 1
	dm = base.F64_convert_i32_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = dm
	*(*float64)(unsafe.Add(a, uint32(f)+3384)) = dm
	jl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = jl
	px = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+3392)) = uint8(px)
	py = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[111]))
	if fZ == py {
		goto W
	}
	if uint32(l1) < uint32(fZ) {
		goto el
	}
	pz = *(*int32)(unsafe.Add(a, _consts[112]))
	f0 = int32(uint32(l1) >> 5)
	f1 = pz + f0&134217472 + f0&224
	v9 = *(*int64)(unsafe.Add(a, uint32(f1)))
	wa = *(*int64)(unsafe.Add(a, uint32(f1)+16))
	if v9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(wa^-1) == 0 {
		goto W
	}
el:
	pA = *(*int32)(unsafe.Add(a, _consts[113]))
	pB = 1
	*(*uint8)(unsafe.Add(a, uint32(pA+int32(uint32(l1)>>9)))) = uint8(pB)
W:
	bK = b + 5728
	cY = jl
	dn = dm
	goto J
ee:
	pr = Fn2538(m, fR, 72)
	a = m.M
	ai = pr
	goto ef
z:
	bT = jf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto V
eg:
	if base.F64_ge(u, float64(0)) == 0 {
		goto em
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto z
	}
em:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	fX = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
en:
	bT = base.I64_extend_i32_u(fX) | -2212217395085312
	goto V
eh:
	ji = 9221120237041090560
	goto ei
X:
	pt = 0
	fV = Fn2516(m, pt, 4)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, _consts[94]))
	cG = fV + pu
	jj = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = jj
	*(*int32)(unsafe.Add(a, uint32(cG))) = base.F64_lt(u, float64(0))
	if uint64(jj) < 4294967296 {
		goto eo
	}
	fW = 2
ep:
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = fW
	fX = fV
	goto en
eo:
	fW = 1
	goto ep
ej:
	jk = -2243003720663040
	goto ek
ec:
	f2 = 72
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[131]))))
	cH = by * 12
	bI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[132])))
	pF = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[133])))
	if uint32(pF) <= uint32(bI) {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[132]))) = bI + f3
	pG = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*uint8)(unsafe.Add(a, uint32(pG+int32(uint32(bI)>>4)))) = uint8(f2)
	aV = bI
er:
	bJ = i + aV
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aV + 16
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = wi
	f4 = b + 1120
	v = *(*float64)(unsafe.Add(a, uint32(f4)))
	jq = *(*int64)(unsafe.Add(a, uint32(f4)+8))
	jr = jq + -1
	if 3 < uint64(jr) {
		goto A
	}
	switch base.I32_wrap_i64(jr) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto es
	}
	js = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(js) {
		goto et
	}
	jt = js
eu:
	bU = jt
Y:
	pK = 0
	pL = *(*int32)(unsafe.Add(a, _consts[94]))
	f8 = pL + aV
	*(*int32)(unsafe.Add(a, uint32(f8))) = 1
	if bU == 0 {
		goto ev
	}
	jv = bU
ew:
	*(*int64)(unsafe.Add(a, uint32(f8+pK)+16)) = jv
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(aV)
	jw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jw
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = wl
	Fn1169(m, b+7888, b+1104, b+1088)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wn
	goto ed
eq:
	pH = Fn2538(m, f3, f2)
	a = m.M
	aV = pH
	goto er
A:
	bU = jq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto Y
es:
	if base.F64_ge(v, float64(0)) == 0 {
		goto ex
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto A
	}
ex:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	f7 = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
ey:
	bU = base.I64_extend_i32_u(f7) | -2212217395085312
	goto Y
et:
	jt = 9221120237041090560
	goto eu
Z:
	pI = 0
	f5 = Fn2516(m, pI, 4)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, _consts[94]))
	cI = f5 + pJ
	ju = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = ju
	*(*int32)(unsafe.Add(a, uint32(cI))) = base.F64_lt(v, float64(0))
	if uint64(ju) < 4294967296 {
		goto ez
	}
	f6 = 2
eA:
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = f6
	f7 = f5
	goto ey
ez:
	f6 = 1
	goto eA
ev:
	jv = -2243003720663040
	goto ew
K:
	wz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = wC
	Fn241(m, b+7888, l1, b+992, b+976)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	AQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	p = cY
	w = dn
	n = wH
	o = AQ
aa:
	wI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = wJ
	Fn2647(m, b+7888, b+960, 87808, 1367936)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = al
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = wK
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if al != 1 {
		goto eB
	}
	if base.F64_eq(bZ, float64(3)) != 0 {
		goto ab
	}
	if base.F64_eq(bZ, float64(1)) != 0 {
		goto ac
	}
	if base.F64_eq(bZ, float64(22)) != 0 {
		goto ad
	}
	W = p
	Y = w
	X = n
	Z = o
e:
	yS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = yT
	Fn2647(m, b+7888, b+624, 4488, 1368872)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c4
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = kg
	*(*int64)(unsafe.Add(a, uint32(l4))) = kg
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c4
	if base.I32_wrap_i64(c4) != 7 {
		p = W
		w = Y
		n = X
		o = Z
		goto aa
	}
	AX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(AX) != 0 {
		p = W
		w = Y
		n = X
		o = Z
		goto aa
	}
	goto b
ae:
	W = 2
	Y = aD
	X = kf
	Z = lJ
	goto e
eC:
	Fn2536(m, 42, 67584)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	Fn2536(m, 42, 67584)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	Fn2536(m, 42, 67584)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	Fn2536(m, 42, 67584)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	Fn2536(m, 42, 67584)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ke = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ke
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = base.F64_convert_i32_s(gS | 65536)
	yP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = yR
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ke
	Fn1564(m, b+7888, b+880, 32888, b+864, 1368800, 1)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	goto b
eH:
	if 9218868437227405311 < base.I64_reinterpret_f64(ax)&9223372036854775807 {
		gR = 0
		goto eI
	}
	lH = float64(4.294967296e+09)
	dD = base.F64_copysign(base.F64_sub(ax, base.F64_mul(base.F64_trunc(base.F64_mul(ax, float64(2.3283064365386963e-10))), lH)), ax)
	if base.F64_lt(dD, float64(0)) != 0 {
		goto eJ
	}
	lI = dD
eK:
	gR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lI))
eI:
	gS = gR
	goto af
ac:
	xu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = xv
	Fn2647(m, b+7888, b+848, 68472, 1368224)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = jP
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jO
	*(*int64)(unsafe.Add(a, uint32(l3))) = jP
	xw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = xx
	Fn2647(m, b+7888, b+832, 87880, 1368296)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = jQ
	jS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gr = base.I32_wrap_i64(jS)
	if gr != 9 {
		goto eL
	}
	xy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = xz
	Fn1132(m, b+7888, b+800)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = xB
eM:
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if xG == 1 {
		gs = b + 5760
		goto eN
	}
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = xI
	Fn1034(m, b+7888, b+784)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	gs = b + 7888
eN:
	aC = *(*float64)(unsafe.Add(a, uint32(gs)))
	if base.F64_lt(base.F64_abs(aC), float64(9.223372036854776e+18)) == 0 {
		goto eO
	}
	gu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
eP:
	gv = gu & 128
	if gv == 0 {
		goto eQ
	}
	gC = int32(uint32(gv)>>7) ^ 1
	c0 = p
	du = w
	c1 = n
	dv = o
eR:
	if gC == 0 {
		W = c0
		Y = du
		X = c1
		Z = dv
		goto e
	}
	c2 = c0
	dw = du
	c3 = c1
	dx = dv
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = c2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = dx
	if gr == 0 {
		goto eF
	}
	j3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = j3
	j4 = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = j4
	x8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j3
	Fn1172(m, b+5552, b+608, b+592, -1554927784)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if ya == 1 {
		gD = b + 5552
		goto eS
	}
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = yc
	Fn1034(m, b+7872, b+576)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	gD = b + 7872
eS:
	aE = *(*float64)(unsafe.Add(a, uint32(gD)))
	if base.F64_lt(base.F64_abs(aE), float64(9.223372036854776e+18)) == 0 {
		goto eT
	}
	gF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
eU:
	j5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = j5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_convert_i32_s(gF | 65536)
	yd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = yf
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j5
	Fn1564(m, b+7888, b+560, 32888, b+544, 1368584, 1)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = yi
	j6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = j6
	if j6 == 1 {
		gG = b + 5728
		goto eV
	}
	yj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = yk
	Fn1034(m, b+7888, b+528)
	a = m.M
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	gG = b + 7888
eV:
	aF = *(*float64)(unsafe.Add(a, uint32(gG)))
	if base.F64_lt(base.F64_abs(aF), float64(9.223372036854776e+18)) == 0 {
		goto eW
	}
	gI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
eX:
	yl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ym
	Fn1034(m, b+7872, b+512)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	lA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	a2 = base.F64_neg(lA)
	if base.F64_lt(base.F64_abs(lA), float64(9.223372036854776e+18)) == 0 {
		goto eY
	}
	gK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
eZ:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	gL = gK & gI
	aG = base.F64_convert_i32_s(gL)
	*(*float64)(unsafe.Add(a, uint32(l6))) = aG
	if jS&4294967295 == 0 {
		goto eE
	}
	j7 = 4680788125209853952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = j7
	j8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = j8
	yn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = yo
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j8
	Fn1172(m, b+7888, b+496, b+480, -1595575382)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = j9
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = yp
	if j9 == 1 {
		gM = b + 5552
		goto e0
	}
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = yr
	Fn1034(m, b+7872, b+464)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	gM = b + 7872
e0:
	aH = *(*float64)(unsafe.Add(a, uint32(gM)))
	if base.F64_lt(base.F64_abs(aH), float64(9.223372036854776e+18)) == 0 {
		goto e1
	}
	gO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
e2:
	if base.F64_lt(base.F64_abs(aG), float64(9.223372036854776e+18)) != 0 {
		gQ = gL
		goto e3
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(aG)&9223372036854775807 {
		gP = 0
		goto e4
	}
	lF = float64(4.294967296e+09)
	dC = base.F64_copysign(base.F64_sub(aG, base.F64_mul(base.F64_trunc(base.F64_mul(aG, float64(2.3283064365386963e-10))), lF)), aG)
	if base.F64_lt(dC, float64(0)) != 0 {
		goto e5
	}
	lG = dC
e6:
	gP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lG))
e4:
	gQ = gP
e3:
	ka = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = ka
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = base.F64_convert_i32_s(gQ | gO)
	ys = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = yu
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ka
	Fn1564(m, b+7888, b+448, 88064, b+432, 1368656, 1)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = yy
	if 33030144 <= uint32(b+7888) {
		goto ah
	}
	qF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(qF-(b+7888)) < 131073 {
		goto ah
	}
	Fn936(m, b+7888)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
ah:
	yz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = yA
	Fn740(m, b+7840, b+416)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	if qI == 0 {
		goto eD
	}
	kb = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = kb
	kc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = kc
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = yC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kc
	Fn1564(m, b+7872, b+400, 87808, b+384, 1149560, 1)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = kd
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = yD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kd
	yE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = yK
	Fn652(m, b+7888, l1, b+368, b+352, b+336, b+320)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	yL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = yO
	Fn579(m, b+7888, b+304, b+288)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = o
	pZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if pZ == 0 {
		goto eG
	}
	jE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = jE
	jF = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = jF
	wT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jE
	Fn1172(m, b+5552, b+272, b+256, -1554927784)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if wV == 1 {
		gc = b + 5552
		goto e7
	}
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wX
	Fn1034(m, b+7872, b+240)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	gc = b + 7872
e7:
	ay = *(*float64)(unsafe.Add(a, uint32(gc)))
	if base.F64_lt(base.F64_abs(ay), float64(9.223372036854776e+18)) == 0 {
		goto e8
	}
	ge = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
e9:
	jG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = jG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_s(ge | 65536)
	wY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jG
	Fn1564(m, b+7888, b+224, 32888, b+208, 1368008, 1)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = w3
	jH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = jH
	if jH == 1 {
		gf = b + 5744
		goto fa
	}
	w4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w5
	Fn1034(m, b+7888, b+192)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	gf = b + 7888
fa:
	az = *(*float64)(unsafe.Add(a, uint32(gf)))
	if base.F64_lt(base.F64_abs(az), float64(9.223372036854776e+18)) == 0 {
		goto fb
	}
	gh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
fc:
	w6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w7
	Fn1034(m, b+7872, b+176)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	li = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	a1 = base.F64_neg(li)
	if base.F64_lt(base.F64_abs(li), float64(9.223372036854776e+18)) == 0 {
		goto fd
	}
	gj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
fe:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	gk = gj & gh
	aA = base.F64_convert_i32_s(gk)
	*(*float64)(unsafe.Add(a, uint32(l2))) = aA
	jI = 4680788125209853952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = jI
	jJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = jJ
	w8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jJ
	Fn1172(m, b+7888, b+160, b+144, -1595575382)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = jK
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = xa
	if jK == 1 {
		gl = b + 5552
		goto ff
	}
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xc
	Fn1034(m, b+7872, b+128)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	gl = b + 7872
ff:
	aB = *(*float64)(unsafe.Add(a, uint32(gl)))
	if base.F64_lt(base.F64_abs(aB), float64(9.223372036854776e+18)) == 0 {
		goto fg
	}
	gn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
fh:
	if base.F64_lt(base.F64_abs(aA), float64(9.223372036854776e+18)) != 0 {
		gq = gk
		goto fi
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(aA)&9223372036854775807 {
		gp = 0
		goto fj
	}
	ln = float64(4.294967296e+09)
	ds = base.F64_copysign(base.F64_sub(aA, base.F64_mul(base.F64_trunc(base.F64_mul(aA, float64(2.3283064365386963e-10))), ln)), aA)
	if base.F64_lt(ds, float64(0)) != 0 {
		goto fk
	}
	lo = ds
fl:
	gp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lo))
fj:
	gq = gp
fi:
	jL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = jL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_s(gq | gn)
	xd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = xf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jL
	Fn1564(m, b+7888, b+112, 88064, b+96, 1368080, 1)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xj
	Fn2647(m, b+7888, b+80, 87880, 1368152)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jM
	xk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xn
	Fn759(m, b+7888, l1, b+64, b+48, b+32)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = xt
	Fn579(m, b+7888, b+16, b)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	goto b
ad:
	wL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = wM
	Fn2647(m, b+7888, b+944, 87960, 1368728)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = jB
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = wN
	if base.I32_wrap_i64(jB) != 7 {
		goto fm
	}
	AR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if base.I32_trunc_sat_f64_u(AR) == 0 {
		W = p
		Y = w
		X = n
		Z = o
		goto e
	}
fm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = o
	pW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if pW == 0 {
		goto eC
	}
	jC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = jC
	jD = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = jD
	wO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = wP
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jC
	Fn1172(m, b+5552, b+928, b+912, -1554927784)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if wQ == 1 {
		gb = b + 5552
		goto fn
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = wS
	Fn1034(m, b+7872, b+896)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	gb = b + 7872
fn:
	ax = *(*float64)(unsafe.Add(a, uint32(gb)))
	if base.F64_lt(base.F64_abs(ax), float64(9.223372036854776e+18)) == 0 {
		goto eH
	}
	gS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
	goto af
eB:
	cJ = base.I32_trunc_sat_f64_u(bZ)
	pU = base.B2i32(base.I32_wrap_i64(al) != 1)
	if base.I32_wrap_i64(al) != 1 {
		goto fo
	}
	if cJ == 3 {
		goto ab
	}
fo:
	if base.I32_wrap_i64(al) != 1 {
		goto fp
	}
	if cJ == 1 {
		goto ac
	}
fp:
	if base.I32_wrap_i64(al) != 1 {
		W = p
		Y = w
		X = n
		Z = o
		goto e
	}
	if cJ != 22 {
		W = p
		Y = w
		X = n
		Z = o
		goto e
	}
	goto ad
e8:
	if 9218868437227405311 < base.I64_reinterpret_f64(ay)&9223372036854775807 {
		gd = 0
		goto fq
	}
	le = float64(4.294967296e+09)
	do = base.F64_copysign(base.F64_sub(ay, base.F64_mul(base.F64_trunc(base.F64_mul(ay, float64(2.3283064365386963e-10))), le)), ay)
	if base.F64_lt(do, float64(0)) != 0 {
		goto fr
	}
	lf = do
fs:
	gd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lf))
fq:
	ge = gd
	goto e9
fr:
	lf = base.F64_add(do, le)
	goto fs
fb:
	if 9218868437227405311 < base.I64_reinterpret_f64(az)&9223372036854775807 {
		gg = 0
		goto ft
	}
	lg = float64(4.294967296e+09)
	dp = base.F64_copysign(base.F64_sub(az, base.F64_mul(base.F64_trunc(base.F64_mul(az, float64(2.3283064365386963e-10))), lg)), az)
	if base.F64_lt(dp, float64(0)) != 0 {
		goto fu
	}
	lh = dp
fv:
	gg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lh))
ft:
	gh = gg
	goto fc
fu:
	lh = base.F64_add(dp, lg)
	goto fv
fd:
	if 9218868437227405311 < base.I64_reinterpret_f64(a1)&9223372036854775807 {
		gi = 0
		goto fw
	}
	lj = float64(4.294967296e+09)
	dq = base.F64_copysign(base.F64_sub(a1, base.F64_mul(base.F64_trunc(base.F64_mul(a1, float64(2.3283064365386963e-10))), lj)), a1)
	if base.F64_lt(dq, float64(0)) != 0 {
		goto fx
	}
	lk = dq
fy:
	gi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lk))
fw:
	gj = gi
	goto fe
fx:
	lk = base.F64_add(dq, lj)
	goto fy
fg:
	if 9218868437227405311 < base.I64_reinterpret_f64(aB)&9223372036854775807 {
		gm = 0
		goto fz
	}
	ll = float64(4.294967296e+09)
	dr = base.F64_copysign(base.F64_sub(aB, base.F64_mul(base.F64_trunc(base.F64_mul(aB, float64(2.3283064365386963e-10))), ll)), aB)
	if base.F64_lt(dr, float64(0)) != 0 {
		goto fA
	}
	lm = dr
fB:
	gm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lm))
fz:
	gn = gm
	goto fh
fA:
	lm = base.F64_add(dr, ll)
	goto fB
fk:
	lo = base.F64_add(ds, ln)
	goto fl
eL:
	xC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = xD
	Fn2647(m, b+7888, b+816, 32888, 1368368)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = xF
	goto eM
eO:
	if 9218868437227405311 < base.I64_reinterpret_f64(aC)&9223372036854775807 {
		gt = 0
		goto fC
	}
	lp = float64(4.294967296e+09)
	dt = base.F64_copysign(base.F64_sub(aC, base.F64_mul(base.F64_trunc(base.F64_mul(aC, float64(2.3283064365386963e-10))), lp)), aC)
	if base.F64_lt(dt, float64(0)) != 0 {
		goto fD
	}
	lq = dt
fE:
	gt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lq))
fC:
	gu = gt
	goto eP
fD:
	lq = base.F64_add(dt, lp)
	goto fE
eQ:
	xJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = xK
	Fn2647(m, b+7888, b+768, 91616, 1368440)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = jT
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = xL
	gw = base.I32_wrap_i64(jT)
	if gw != 33 {
		goto fF
	}
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = xN
	qh = 0
	qi = m.G0
	g = qi - 48
	m.G0 = g
	gx = *(*int32)(unsafe.Add(a, _consts[94]))
	AS = *(*float64)(unsafe.Add(a, uint32(b+752)))
	cK = gx + base.I32_trunc_sat_f64_u(AS)
	qj = *(*int32)(unsafe.Add(a, uint32(cK)))
	if qj == qh {
		goto fG
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if qk != 0 {
		goto fH
	}
fG:
	jU = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = jU
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = jU
k:
	jW = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = jW
	xO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = xO
	gy = base.I32_wrap_i64(jW)
	if gy == 33 {
		goto fI
	}
	if gy != 6 {
		goto fJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = 4665131079630323712
ai:
	m.G0 = g + 48
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = xS
	qm = Fn2628(m, b+736, 7648, 8)
	a = m.M
	aD = base.F64_convert_i32_s(qm)
fK:
	if base.F64_eq(aD, float64(0)) != 0 {
		goto fL
	}
	c2 = 2
	dw = aD
	c3 = n
	dx = o
	goto ag
fF:
	if gw == 6 {
		goto fM
	}
	lr = float64(0)
fN:
	aD = lr
	goto fK
fH:
	ql = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	U = *(*int64)(unsafe.Add(a, uint32(gx+ql)))
	if U == 0 {
		jV = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = jV
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = jV
		goto k
	}
	if !(18444492273895866367 < uint64(U)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = U
		goto k
	}
	if U&4398046511104 != 0 {
		Fn2517(m, g+32, U)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto k
fJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = 4665148671816368128
	goto ai
fI:
	xP = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = xQ
	Fn1316(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 195
	AT = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(AT))
	goto ai
fM:
	lr = float64(1)
	goto fN
fL:
	qn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	if qn != 7 {
		goto fO
	}
	AU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	if base.I32_trunc_sat_f64_u(AU) == 0 {
		kf = n
		lJ = o
		goto ae
	}
fO:
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = xU
	Fn2647(m, b+7888, b+720, 91648, 1368512)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = jX
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = xV
	gz = base.I32_wrap_i64(jX)
	if gz != 33 {
		goto fP
	}
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = xX
	qp = 0
	qq = m.G0
	h = qq - 48
	m.G0 = h
	gA = *(*int32)(unsafe.Add(a, _consts[94]))
	AV = *(*float64)(unsafe.Add(a, uint32(b+704)))
	cL = gA + base.I32_trunc_sat_f64_u(AV)
	qr = *(*int32)(unsafe.Add(a, uint32(cL)))
	if qr == qp {
		goto fQ
	}
	qs = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if qs != 0 {
		goto fR
	}
fQ:
	jY = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = jY
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = jY
l:
	j0 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = j0
	xY = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = xY
	gB = base.I32_wrap_i64(j0)
	if gB == 33 {
		goto fS
	}
	if gB != 6 {
		goto fT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 4665131079630323712
aj:
	m.G0 = h + 48
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x2
	qu = Fn2628(m, b+688, 7648, 8)
	a = m.M
	b0 = base.F64_convert_i32_s(qu)
fU:
	if base.F64_ne(b0, float64(0)) != 0 {
		goto fV
	}
	kf = 2
	lJ = b0
	goto ae
fP:
	if gz == 6 {
		goto fW
	}
	ls = float64(0)
fX:
	b0 = ls
	goto fU
fR:
	qt = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	V = *(*int64)(unsafe.Add(a, uint32(gA+qt)))
	if V == 0 {
		jZ = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = jZ
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = jZ
		goto l
	}
	if !(18444492273895866367 < uint64(V)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = V
		goto l
	}
	if V&4398046511104 != 0 {
		Fn2517(m, h+32, V)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto l
fT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 4665148671816368128
	goto aj
fS:
	xZ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = x0
	Fn1316(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	AW = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(AW))
	goto aj
fW:
	ls = float64(1)
	goto fX
fV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = l
	lt = *(*float64)(unsafe.Add(a, uint32(f)+3336))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3344)))
	if cZ != 7 {
		goto fY
	}
	if base.I32_trunc_sat_f64_u(lt) == 0 {
		j1 = 2
		c2 = j1
		dw = aD
		c3 = j1
		dx = b0
		goto ag
	}
fY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cZ
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = x5
	Fn1719(m, b+4320, b+672, b+656)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if 1 < uint64(j2+-1) {
		goto fZ
	}
	lu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	lv = float64(0)
	cM = base.F64_gt(lu, lv) | base.F64_lt(lu, lv) ^ 1
ak:
	gC = cM
	c0 = 2
	du = aD
	c1 = 37
	dv = l
	goto eR
fZ:
	if base.B2i32(j2 == 0) != 0 {
		cM = 1
		goto ak
	}
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x7
	qw = Fn2522(m, b+640)
	a = m.M
	cM = base.B2i32(qw == 0)
	goto ak
eT:
	if 9218868437227405311 < base.I64_reinterpret_f64(aE)&9223372036854775807 {
		gE = 0
		goto f0
	}
	lw = float64(4.294967296e+09)
	dy = base.F64_copysign(base.F64_sub(aE, base.F64_mul(base.F64_trunc(base.F64_mul(aE, float64(2.3283064365386963e-10))), lw)), aE)
	if base.F64_lt(dy, float64(0)) != 0 {
		goto f1
	}
	lx = dy
f2:
	gE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lx))
f0:
	gF = gE
	goto eU
f1:
	lx = base.F64_add(dy, lw)
	goto f2
eW:
	if 9218868437227405311 < base.I64_reinterpret_f64(aF)&9223372036854775807 {
		gH = 0
		goto f3
	}
	ly = float64(4.294967296e+09)
	dz = base.F64_copysign(base.F64_sub(aF, base.F64_mul(base.F64_trunc(base.F64_mul(aF, float64(2.3283064365386963e-10))), ly)), aF)
	if base.F64_lt(dz, float64(0)) != 0 {
		goto f4
	}
	lz = dz
f5:
	gH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lz))
f3:
	gI = gH
	goto eX
f4:
	lz = base.F64_add(dz, ly)
	goto f5
eY:
	if 9218868437227405311 < base.I64_reinterpret_f64(a2)&9223372036854775807 {
		gJ = 0
		goto f6
	}
	lB = float64(4.294967296e+09)
	dA = base.F64_copysign(base.F64_sub(a2, base.F64_mul(base.F64_trunc(base.F64_mul(a2, float64(2.3283064365386963e-10))), lB)), a2)
	if base.F64_lt(dA, float64(0)) != 0 {
		goto f7
	}
	lC = dA
f8:
	gJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lC))
f6:
	gK = gJ
	goto eZ
f7:
	lC = base.F64_add(dA, lB)
	goto f8
e1:
	if 9218868437227405311 < base.I64_reinterpret_f64(aH)&9223372036854775807 {
		gN = 0
		goto f9
	}
	lD = float64(4.294967296e+09)
	dB = base.F64_copysign(base.F64_sub(aH, base.F64_mul(base.F64_trunc(base.F64_mul(aH, float64(2.3283064365386963e-10))), lD)), aH)
	if base.F64_lt(dB, float64(0)) != 0 {
		goto ga
	}
	lE = dB
gb:
	gN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lE))
f9:
	gO = gN
	goto e2
ga:
	lE = base.F64_add(dB, lD)
	goto gb
e5:
	lG = base.F64_add(dC, lF)
	goto e6
eJ:
	lI = base.F64_add(dD, lH)
	goto eK
H:
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = yX
	Fn2647(m, b+5728, b+3088, 87848, 1364336)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	if qW == 7 {
		goto gc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 0
al:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = c6
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = y4
	if 1 < uint64(c6+-1) {
		goto gd
	}
	lL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	lM = float64(0)
	if base.F64_gt(lL, lM)|base.F64_lt(lL, lM) == 1 {
		goto am
	}
B:
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = y8
	goto aM
gc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = 2
	AZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	gT = base.I32_trunc_sat_f64_u(AZ)
	if gT != 0 {
		goto ge
	}
	lK = float64(1)
gf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = lK
	if gT != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 37
	A0 = *(*float64)(unsafe.Add(a, uint32(j)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = A0
	kh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = kh
	c5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = c5
	ki = int64(*(*uint8)(unsafe.Add(a, uint32(j)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = ki
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = yY
	aW = b + 3072
	aj = b + 3056
	qX = m.G0
	H = qX - 32
	m.G0 = H
	kj = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if kj != c5 {
		goto gg
	}
	yZ = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	A1 = *(*float64)(unsafe.Add(a, uint32(aW)))
	A2 = *(*float64)(unsafe.Add(a, uint32(aj)))
	bL = base.B2i32(yZ == 1) & base.F64_eq(A1, A2)
C:
	m.G0 = H + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = base.F64_convert_i32_s(bL)
	goto al
ge:
	lK = float64(0)
	goto gf
gg:
	gU = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gV = base.I32_wrap_i64(kj)
	if gV&-129 != 67 {
		goto gh
	}
	if gU&-129 == 67 {
		y0 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = y0
		y1 = *(*int64)(unsafe.Add(a, uint32(aW)))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = y1
		y2 = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(H))) = y2
		y3 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = y3
		qY = Fn2629(m, H+16, H)
		a = m.M
		bL = qY
		goto C
	}
gh:
	if gV != gU {
		bL = 0
		goto C
	}
	A3 = *(*float64)(unsafe.Add(a, uint32(aW)))
	A4 = *(*float64)(unsafe.Add(a, uint32(aj)))
	bL = base.B2i32(base.I32_trunc_sat_f64_u(A3) == base.I32_trunc_sat_f64_u(A4))
	goto C
am:
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+3360)) = uint8(q0)
	kk = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(j)+3352)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = kk
	goto B
gd:
	if c6 == 0 {
		goto B
	}
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = y6
	qZ = Fn2522(m, b+3040)
	a = m.M
	if qZ == 0 {
		goto B
	}
	goto am
c:
	zL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = zM
	Fn2647(m, b+5648, b+2720, 87984, 1364696)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = kv
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = zN
	if base.I32_wrap_i64(kv) != 7 {
		goto gi
	}
	A5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(A5) == 0 {
		goto gj
	}
gi:
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = zR
	Fn1740(m, b+5632, b+2704, b+2688)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
gk:
	z3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = z8
	Fn500(m, b+5664, l1, b+2576, b+2560, b+2544)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	goto b
aN:
	Fn2536(m, 42, 67584)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(aI)&9223372036854775807 {
		gX = 0
		goto gl
	}
	lN = float64(4.294967296e+09)
	dE = base.F64_copysign(base.F64_sub(aI, base.F64_mul(base.F64_trunc(base.F64_mul(aI, float64(2.3283064365386963e-10))), lN)), aI)
	if base.F64_lt(dE, float64(0)) != 0 {
		goto gm
	}
	lO = dE
gn:
	gX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lO))
gl:
	gY = gX
	goto aQ
gm:
	lO = base.F64_add(dE, lN)
	goto gn
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(aJ)&9223372036854775807 {
		g0 = 0
		goto gp
	}
	lP = float64(4.294967296e+09)
	dF = base.F64_copysign(base.F64_sub(aJ, base.F64_mul(base.F64_trunc(base.F64_mul(aJ, float64(2.3283064365386963e-10))), lP)), aJ)
	if base.F64_lt(dF, float64(0)) != 0 {
		goto gq
	}
	lQ = dF
gr:
	g0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lQ))
gp:
	g1 = g0
	goto aT
gq:
	lQ = base.F64_add(dF, lP)
	goto gr
aU:
	g2 = base.I32_wrap_i64(kr)
	if g2&-129 != 67 {
		goto gs
	}
	if bM&127 == 67 {
		goto gt
	}
gs:
	if g2 != bM {
		goto c
	}
	if base.I32_trunc_sat_f64_u(lR) == base.I32_trunc_sat_f64_u(dG) {
		goto I
	}
	goto c
gt:
	zz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = zC
	q8 = Fn2629(m, b+2832, b+2816)
	a = m.M
	if q8 == 0 {
		goto c
	}
	goto I
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(aK)&9223372036854775807 {
		g4 = 0
		goto gu
	}
	lS = float64(4.294967296e+09)
	dH = base.F64_copysign(base.F64_sub(aK, base.F64_mul(base.F64_trunc(base.F64_mul(aK, float64(2.3283064365386963e-10))), lS)), aK)
	if base.F64_lt(dH, float64(0)) != 0 {
		goto gv
	}
	lT = dH
gw:
	g4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lT))
gu:
	g5 = g4
	goto aX
gv:
	lT = base.F64_add(dH, lS)
	goto gw
gj:
	zS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = zT
	g6 = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g6<<1)+uint32(_consts[131]))))
	cN = g6 * 12
	bN = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[132])))
	rf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[133])))
	if uint32(rf) <= uint32(bN) {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[132]))) = bN + g7
	rg = *(*int32)(unsafe.Add(a, _consts[134]))
	rh = 72
	*(*uint8)(unsafe.Add(a, uint32(rg+int32(uint32(bN)>>4)))) = uint8(rh)
	ak = bN
gy:
	rj = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[94]))
	bO = g8 + ak
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = rj
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 4
	g9 = ak + 16
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	base.MemoryFill(m, g8+g9, int32(0), int32(32))
	zU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = zV
	ha = b + 2672
	x = *(*float64)(unsafe.Add(a, uint32(ha)))
	kw = *(*int64)(unsafe.Add(a, uint32(ha)+8))
	kx = kw + -1
	if 3 < uint64(kx) {
		goto D
	}
	switch base.I32_wrap_i64(kx) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto gz
	}
	ky = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(ky) {
		goto gA
	}
	kz = ky
gB:
	bV = kz
an:
	rm = 0
	rn = *(*int32)(unsafe.Add(a, _consts[94]))
	he = rn + ak
	*(*int32)(unsafe.Add(a, uint32(he))) = 1
	if bV == 0 {
		goto gC
	}
	kB = bV
gD:
	*(*int64)(unsafe.Add(a, uint32(he+rm)+16)) = kB
	*(*int32)(unsafe.Add(a, uint32(Q+ak))) = 1
	kC = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = kC
	kD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = kD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = base.F64_convert_i32_u(ak)
	kE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = kE
	kF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = kF
	kG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kD
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = zW
	Fn1402(m, b+5584, b+2656, b+2640, b+2624)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	if rp == 0 {
		goto aY
	}
	zX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = z0
	Fn1564(m, b+5568, b+2608, 87984, b+2592, 1364768, 1)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = z2
	goto gk
gx:
	ri = Fn2538(m, g7, 72)
	a = m.M
	ak = ri
	goto gy
D:
	bV = kw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto an
gz:
	if base.F64_ge(x, float64(0)) == 0 {
		goto gE
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto D
	}
gE:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto ao
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto ao
	}
	hd = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
gF:
	bV = base.I64_extend_i32_u(hd) | -2212217395085312
	goto an
gA:
	kz = 9221120237041090560
	goto gB
ao:
	rk = 0
	hb = Fn2516(m, rk, 4)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, _consts[94]))
	cO = hb + rl
	kA = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = kA
	*(*int32)(unsafe.Add(a, uint32(cO))) = base.F64_lt(x, float64(0))
	if uint64(kA) < 4294967296 {
		goto gG
	}
	hc = 2
gH:
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = hc
	hd = hb
	goto gF
gG:
	hc = 1
	goto gH
gC:
	kB = -2243003720663040
	goto gD
}
func Fn1709(m *base.Module) {
	a := m.M
	var e, F, f, l, G, w, H, I, J, d, x, n, o, g, h, p int32
	var y, i, z, K, q, L, A, r, N, O, s, B, j, P, t, C int32
	var Q, b, R, D int64
	var E, S, c, k, u, v float64
	e = *(*int32)(unsafe.Add(a, _consts[276]))
	F = m.G0
	f = F - 16
	m.G0 = f
	l = 1
	if e < l {
		t = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	w = int32(uint32(e) >> 5)
	Q = *(*int64)(unsafe.Add(a, uint32(G+w&67108608+w&224)))
	if int64(uint64(Q)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		t = l
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[277]))
	J = *(*int32)(unsafe.Add(a, _consts[278]))
	if J != 0 {
		goto d
	}
	d = H
e:
	x = *(*int32)(unsafe.Add(a, _consts[94]))
	n = x + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(o) <= uint32(d) {
		j = d
		goto f
	}
	g = e + d<<4 + x + 16
	h = d
	p = d
g:
	b = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	if 18444492273895866367 < uint64(b) {
		goto h
	}
	E = base.F64_reinterpret_i64(b)
	i = 1
	k = E
	u = E
b:
	z = base.I32_trunc_sat_f64_s(u)
	if z < 1 {
		q = i
		v = k
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(z) < uint32(K) {
		goto i
	}
	q = i
	v = k
c:
	L = Fn2575(m, v, q)
	a = m.M
	if L == 0 {
		s = h
		goto j
	}
i:
	if p == h {
		goto k
	}
	A = 4
	r = n + 8 + h<<(uint(A)%32)
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(r))) = b
	O = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
k:
	s = h + 1
j:
	B = p + 1
	if o != B {
		g = g + 16
		h = s
		p = B
		goto g
	}
	j = s
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	P = *(*int32)(unsafe.Add(a, _consts[278]))
	if P != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[277])) = j
l:
	t = base.B2i32(j != o)
a:
	m.G0 = f + 16
	if t == 0 {
		goto m
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[279])) = C
	*(*int32)(unsafe.Add(a, _consts[280])) = C
m:
	return
d:
	d = I
	goto e
h:
	if b&4398046511104 == 0 {
		goto n
	}
	Fn2517(m, f, b)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	S = *(*float64)(unsafe.Add(a, uint32(f)))
	c = S
	D = R
o:
	y = base.I32_wrap_i64(D)
	if y == 4 {
		goto p
	}
	i = y
	k = c
	u = c
	goto b
n:
	c = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	D = int64(uint64(b)>>43) & 255
	goto o
p:
	if base.F64_lt(c, float64(2.251799813685248e+15)) != 0 {
		q = 4
		v = c
		goto c
	}
	i = 4
	k = c
	u = base.F64_add(c, float64(-2.251799813685248e+15))
	goto b
}
func Fn2508(m *base.Module) {
	return
}
