package p8

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p7"
	"unsafe"
)

func Fn1318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, pS, b, en, gP, r, s, J, N, Y, aa, ac, ab, ad, ae, ap int32
	var bS, bT, ca, cb, df, dg, dh, di, dz, dA, dB, dC, dD, eo, pT, pU int32
	var pV, bU, X, dE, dF, cc, cd, ce, pW, pX, ep, eq, er, pY, dj, dk int32
	var dl, dm, pZ, p0, p1, p2, dG, dH, p3, es, et, p4, p5, gQ, gR, p6 int32
	var p7, gS, eu, ev, du, gT, p8, p9, gU, qa, gV, qb, gW, gX, k, l int32
	var n, o, h, i, p, j, q, c, g, f, e, gY, qc, qd, qe, qf int32
	var qg, ew, dn, C, gZ, qh, g0, g1, D, E, F, qi, ex, G, g2, qj int32
	var ey, g3, H, qk, ez, I, g4, ql, qm, qn, qo, g5, qp, qq, dI, dJ int32
	var qr, qs, qt, qu, g6, dK, dL, qv, c6, eA, qw, eB, qx, qy, g7, qz int32
	var eC, qA, qB, qC, qD, qE, qF, qG, qH, dM, qI, g8, qJ, eD, g9, ha int32
	var dN, qK, hb, qL, eE, hc, hd, dO, qM, he, qN, eF, hf, hg, dP, qO int32
	var hh, qP, eG, hi, hj, dQ, qQ, hk, qR, eH, hl, hm, dR, qS, hn, qT int32
	var eI, ho, hp, dS, qU, hq, qV, eJ, hr, hs, qW, qX, qY, dT, qZ, ht int32
	var q0, eK, hu, hv, dU, q1, hw, q2, eL, hx, hy, dV, q3, hz, q4, eM int32
	var hA, hB, dW, q5, hC, q6, eN, hD, hE, dX, q7, hF, q8, eO, hG, hH int32
	var dY, q9, hI, ra, eP, hJ, hK, dZ, rb, hL, rc, eQ, hM, hN, rd, re int32
	var hO, hP, hQ, eR, d0, rf, rg, rh, bI, d1, hR, hS, ri, hT, rj, eS int32
	var hU, hV, rk, hW, rl, rm, rn, ro, hX, hY, rp, hZ, rq, eT, h0, h1 int32
	var rr, h2, rs, eU, h3, h4, rt, h5, ru, eV, h6, h7, rv, h8, rw, eW int32
	var h9, ia, rx, d2, ry, eX, V, ib, rz, ic, eY, W, id, rA, rB, rC int32
	var rD, ie, rE, rF, rG, rH, ig, rI, rJ, rK, rL, eZ, rM, e0, rN, rO int32
	var ih, rP, rQ, rR, rS, rT, rU, rV, rW, rX, d3, rY, ii, rZ, e1, ij int32
	var ik, d4, r0, il, r1, e2, im, in, d5, r2, io, r3, e3, ip, iq, d6 int32
	var r4, ir, r5, e4, is, it, d7, r6, iu, r7, e5, iv, iw, d8, r8, ix int32
	var r9, e6, iy, iz, d9, sa, iA, sb, e7, iB, iC, sc, sd, se, iD, iE int32
	var sf, iF, sg, e8, iG, iH, sh, iI, si, e9, iJ, iK, sj, iL, sk, fa int32
	var iM, iN, sl, iO, sm, fb, iP, iQ, sn, iR, so, fc, iS, iT, sp, sq int32
	var iU, iV, iW, fd, ea, sr, ss, st, bJ, eb, iX, su, iY, sv, fe, iZ int32
	var i0, sw, sx, i1, i2, sy, i3, sz, ff, i4, i5, sA, i6, sB, sC, sD int32
	var sE, i7, i8, sF, i9, sG, fg, ja, jb, sH, jc, sI, fh, jd, je, sJ int32
	var jf, sK, fi, jg, jh, sL, ji, sM, fj, jj, jk, sN, sO, sP, fk, sQ int32
	var ec, jl, sR, sS, sT, sU, sV, sW, jm, fl, be, bf, sX, sY, jn, sZ int32
	var s0, jo, jp, s1, s2, jq, fm, fn, dv, jr, s3, s4, js, s5, jt, s6 int32
	var ju, jv, a7, a8, bg, bh, bi, bj, a9, bk, ba, bb, as, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, aq, bc, at, bu, jw, s7, s8, s9, ta, tb int32
	var tc, jx, fo, td, te, tf, tg, th, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var ti, tj, tk, tl, tm, tn, to, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, bV, bW, bX, bY, cq, cr, cs, ct, cu, cv, cw, bZ, b0, tp int32
	var tq, tr, ts, tt, tu, tv, tw, fp, fq, fr, tx, jy, jz, fs, jA, jB int32
	var ty, ft, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM int32
	var tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX int32
	var aS, t, v, x, z, u, w, y, A, B, K, L, O, P, Q, jC int64
	var tY, tZ, t0, t1, jD, jE, t2, t3, t4, t5, fu, t6, t7, jF, t8, jG int64
	var t9, ua, ub, uc, ud, ue, jH, uf, ug, uh, ui, jI, uj, uk, ul, jJ int64
	var um, jK, jL, jM, un, uo, up, uq, ur, us, jN, jO, jP, ut, uu, uv int64
	var uw, do, ux, jQ, uy, dp, fv, jR, jS, uz, uA, uB, uC, uD, uE, bd int64
	var jT, jU, uF, uG, uH, uI, jV, c7, uJ, uK, uL, jW, uM, uN, uO, uP int64
	var jX, jY, jZ, uQ, uR, uS, uT, j0, j1, j2, uU, uV, j3, uW, uX, uY int64
	var uZ, u0, u1, u2, u3, u4, u5, u6, u7, fw, u8, u9, va, vb, vc, j4 int64
	var vd, ve, vf, vg, vh, vi, vj, vk, vl, j5, vm, vn, j6, j7, vo, vp int64
	var vq, vr, vs, vt, vu, vv, j8, vw, vx, j9, ka, kb, kc, kd, fx, vy int64
	var vz, ke, kf, kg, kh, ki, fy, vA, vB, kj, kk, kl, km, kn, fz, vC int64
	var vD, ko, kp, kq, kr, ks, fA, vE, vF, kt, ku, kv, kw, kx, fB, vG int64
	var vH, ky, kz, kA, kB, kC, fC, kD, kE, kF, kG, kH, kI, kJ, fD, vI int64
	var vJ, vK, vL, vM, vN, vO, kK, kL, vP, vQ, vR, vS, kM, vT, vU, vV int64
	var vW, kN, kO, kP, kQ, kR, fE, vX, vY, kS, kT, kU, kV, kW, fF, vZ int64
	var v0, kX, kY, kZ, k0, k1, fG, v1, v2, k2, k3, k4, k5, k6, fH, v3 int64
	var v4, k7, k8, k9, la, lb, fI, v5, v6, lc, ld, le, lf, lg, fJ, lh int64
	var li, lj, lk, ll, lm, ln, fK, v7, v8, v9, wa, wb, wc, wd, we, wf int64
	var wg, lo, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, lp, lq int64
	var lr, ls, lt, lu, lv, ed, lw, lx, wt, wu, wv, ww, wx, wy, ly, wz int64
	var wA, wB, wC, wD, wE, wF, wG, lz, lA, lB, lC, lD, lE, lF, lG, lH int64
	var lI, lJ, c8, fL, lK, lL, lM, lN, lO, lP, dq, fM, lQ, lR, lS, lT int64
	var dw, fN, lU, lV, lW, lX, ee, fO, wH, wI, wJ, wK, wL, wM, wN, wO int64
	var R, S, T, U, fP, lY, wP, wQ, wR, wS, wT, wU, wV, wW, lZ, wX int64
	var wY, wZ, w0, l4, l5, w1, l6, w2, w3, w4, w5, w6, w7, w8, w9, xa int64
	var xb, xc, xd, xe, ef, xf, xg, xh, xi, fQ, xj, fR, l7, l8, xk, xl int64
	var xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, fS int64
	var xB, xC, xD, l9, xE, xF, ma, mb, mc, md, xG, xH, me, mf, xI, xJ int64
	var mg, xK, xL, mh, mi, xM, xN, xO, mj, mk, ml, xP, xQ, mm, mn, mo int64
	var mp, mq, mr, fT, ms, mt, mu, mv, mw, mx, my, fU, xR, xS, mz, mA int64
	var mB, mC, mD, fV, xT, xU, mE, mF, mG, mH, mI, fW, xV, xW, mJ, mK int64
	var mL, mM, mN, fX, xX, xY, mO, mP, mQ, mR, mS, fY, mT, mU, mV, mW int64
	var mX, mY, mZ, fZ, xZ, x0, x1, x2, x3, x4, x5, x6, m0, m1, m2, m3 int64
	var x7, x8, f0, x9, m4, m5, m6, m7, m8, m9, na, nb, cx, f1, nc, nd int64
	var ne, nf, ng, nh, c9, f2, ni, nj, nk, nl, nm, nn, dr, f3, no, np int64
	var nq, nr, dx, f4, ns, nt, nu, nv, eg, f5, ya, yb, yc, yd, ye, yf int64
	var yg, yh, yi, yj, yk, yl, ym, yn, nw, nx, ny, nz, nA, nB, nC, eh int64
	var nD, yo, yp, yq, yr, ys, yt, yu, yv, nE, nF, nG, nH, nI, nJ, nK int64
	var ei, nL, nM, yw, yx, yy, yz, yA, yB, yC, yD, yE, f6, f7, f8, f9 int64
	var ga, yF, yG, yH, yI, yJ, yK, yL, yM, gb, gc, yN, yO, nN, nO, nP int64
	var nQ, nR, nS, nT, nU, nV, nW, da, gd, nX, nY, nZ, n0, n1, n2, ds int64
	var ge, n3, n4, n5, n6, dy, gf, n7, n8, n9, oa, ej, gg, yP, yQ, yR int64
	var yS, yT, yU, yV, yW, ob, oc, od, oe, of, og, oh, oi, oj, yX, yY int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, yZ, y0, ag, ah, ai, aj, ak int64
	var al, am, an, ao, y1, y2, y3, y4, ok, ek, ol, y5, y6, om, y7, y8 int64
	var y9, za, on, zb, zc, zd, ze, oo, zf, op, zg, zh, oq, or, zi, zj int64
	var os, zk, ot, zl, zm, zn, zo, zp, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, zq, zr, zs, ou, ov, zt, zu, zv, zw, zx, zy int64
	var zz, zA, zB, zC, zD, zE, zF, zG, zH, ow, ox, gr, gs, oy, oz, zI int64
	var zJ, zK, zL, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var zM, zN, oA, oB, gt, oC, oD, oE, zO, zP, zQ, zR, oF, oG, zS, zT int64
	var oH, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, oI, zU int64
	var zV, zW, zX, zY, zZ, oJ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9 int64
	var Aa, Ab, oK, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao int64
	var Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, oL, Ay, Az int64
	var el, af, gu, gv, AA, AB, AC, AD, oM, oN, AE, AF, oO, AG, AH, d float64
	var AI, AJ, AK, oP, AL, oQ, AM, AN, oR, oS, oT, AO, db, oU, gw, oV float64
	var AP, dc, oW, gx, oX, AQ, dd, oY, gy, oZ, AR, AS, gz, gA, AT, AU float64
	var bK, gB, gC, gD, o0, gE, o1, AV, AW, o2, o3, gF, o4, AX, o5, o6 float64
	var o7, AY, AZ, cL, A0, o8, cM, A1, o9, cN, A2, pa, cO, A3, pb, cP float64
	var A4, pc, cQ, A5, pd, cR, A6, pe, A7, pf, A8, A9, cS, Ba, pg, cT float64
	var Bb, ph, cU, Bc, pi, cV, Bd, pj, cW, Be, pk, cX, Bf, pl, cY, Bg float64
	var pm, pn, Bh, Bi, b1, Bj, po, bL, gG, bM, b2, em, Bk, Bl, de, pp float64
	var gH, pq, dt, pr, gI, ps, pt, Bm, Bn, Bo, pu, gJ, pv, gK, pw, Bp float64
	var Bq, px, py, pz, pA, pB, pC, Br, Bs, Bt, cZ, Bu, pD, c0, Bv, pE float64
	var c1, Bw, pF, c2, Bx, pG, c3, By, pH, c4, Bz, pI, c5, BA, pJ, bN float64
	var bO, b3, b4, b5, BB, BC, b6, b7, bP, bQ, b8, b9, gL, pK, gM, pL float64
	var BD, pM, pN, BE, gN, pO, BF, pP, gO, ar, BG, BH, BI, pQ, pR, a6 float64
	var BJ, bR, BK, BL, BM, BN float64
	_, _, _, _, _, _, _, _, _ = p7, p8, qt, s0, s2, s3, s9, tb, tn
	Z = 0
	aS = 0
	pS = m.G0
	b = pS - 11792
	m.G0 = b
	en = 33030144
	gP = -1
	r = Z
	s = Z
	t = aS
	v = aS
	x = aS
	z = aS
	u = aS
	w = aS
	y = aS
	A = aS
	B = aS
	J = Z
	N = Z
	K = aS
	L = aS
	O = aS
	P = aS
	Y = Z
	aa = Z
	ac = Z
	ab = Z
	ad = Z
	ae = Z
	ap = Z
	bS = Z
	bT = Z
	ca = Z
	cb = Z
	df = Z
	dg = Z
	dh = Z
	di = Z
	dz = Z
	dA = Z
	dB = Z
	dC = Z
	dD = Z
	el = float64(0)
	eo = Z
b5:
	switch gP + -1 {
	case 0:
		k = bS
		l = bT
		n = ca
		o = cb
		h = df
		i = dg
		p = dh
		j = di
		q = dz
		c = dA
		g = dB
		f = dC
		e = dD
		d = el
		gY = eo
		goto v
	case 1:
		a7 = r
		a8 = s
		bv = t
		bw = v
		bx = x
		by = z
		bz = u
		bA = w
		bB = y
		bC = A
		bD = B
		bg = J
		bh = N
		bE = K
		bF = L
		bG = O
		bH = P
		bi = Y
		bj = aa
		a9 = ac
		bk = ab
		ba = ad
		bb = ae
		as = ap
		bl = bS
		bm = bT
		bn = ca
		bo = cb
		bp = df
		bq = dg
		br = dh
		bs = di
		bt = dz
		aq = dA
		bc = dB
		at = dC
		bu = dD
		ar = el
		jw = eo
		goto w
	default:
	}
	if uint32(en) <= uint32(b+5232) {
		goto x
	}
	pT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(pT-(b+5232)) < 131073 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = el
	Fn1427(m, b+5232)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
x:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Q
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Q
	jC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = jC
	af = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = af
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jC
	bU = *(*int32)(unsafe.Add(a, _consts[122]))
	X = bU + l1
	gu = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[124]))))
	gv = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[125])))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[126]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.I64_extend_i32_u(dF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.I64_extend_i32_u(dE) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = gu
	cc = X + 9480
	cd = b + 5208
	ce = b + 5224
	if dF != 1 {
		goto b6
	}
	if dE&255 != 1 {
		goto h
	}
	if base.F64_eq(gv, gu) != 0 {
		goto i
	}
h:
	pX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pX == 0 {
		goto b7
	}
	jD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = jD
	jE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = jE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jE
	t2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t3
	ep = b + 16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	if eq < 6 {
		goto y
	}
	if eq&2147483519 == 67 {
		goto y
	}
	AA = *(*float64)(unsafe.Add(a, uint32(ep)))
	if base.B2i32(eq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(AA) != 0) != 0 {
		er = ep
		goto b8
	}
y:
	er = b
b8:
	t4 = *(*int64)(unsafe.Add(a, uint32(er)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t5
d:
	m.G0 = b + 11792
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Az
	goto d
ca:
	if oK == 0 {
		goto cb
	}
	Aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ax
	goto d
a:
	tx = int32(m.ExcTag)
	Ai = int64(m.ExcVals[0])
	m.ExcPending = 0
	if tx == 0 {
		goto cc
	}
	m.ExcPending = 1
cd:
	return
z:
	*(*int64)(unsafe.Add(a, uint32(b0))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = bR
	oI = int64(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = oI
	BK = *(*float64)(unsafe.Add(a, uint32(bW)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = BK
	if oI != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	Fn3694(m, 42, 85048)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a6
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = zN
	Fn3806(m, b+3112, b+336, 91560, 1353968)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = oB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oB
	Fn3806(m, b+3096, b+320, 147208, 1354040)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = gt
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = gt
	if base.I32_wrap_i64(gt) != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a6
	Fn3694(m, 42, 85048)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	goto c
w:
	if jw != 0 {
		goto cg
	}
	*(*int64)(unsafe.Add(a, uint32(at))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ar
	zq = int64(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*int64)(unsafe.Add(a, uint32(as))) = zq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a7
	BG = *(*float64)(unsafe.Add(a, uint32(a7)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = BG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ar
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = zs
	Fn3806(m, b+3192, b+416, 177744, 1353752)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ou
	*(*int64)(unsafe.Add(a, uint32(ba))) = 37
	zt = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+976)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = zt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ar
	BH = *(*float64)(unsafe.Add(a, uint32(aq)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = BH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ar
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = zB
	Fn2469(m, b+3176, b+400, b+384, b+368, b+352)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	s9 = 0
	ta = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = ta + -1
	au = a7
	av = a8
	aT = bv
	aU = bw
	aV = bx
	aW = by
	aX = bz
	aY = bA
	aZ = bB
	a0 = bC
	a1 = bD
	aw = bg
	ax = bh
	a2 = bE
	a3 = bF
	a4 = bG
	a5 = bH
	ay = bi
	az = bj
	aA = a9
	aB = bk
	aC = ba
	aD = bb
	aE = as
	aF = bl
	aG = bm
	aH = bn
	aI = bo
	aJ = bp
	aK = bq
	aL = br
	aM = bs
	aN = bt
	aO = aq
	aP = bc
	aQ = at
	aR = bu
	a6 = ar
	goto b
v:
	if gY != 0 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int64)(unsafe.Add(a, uint32(f))) = jM
	AI = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = AI
	if jM != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	goto c
i:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = af
	fu = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = fu
	AB = *(*float64)(unsafe.Add(a, uint32(X)+2760))
	t6 = int64(*(*uint8)(unsafe.Add(a, uint32(X)+2768)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = af
	AC = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[134]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = fu
	t7 = int64(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[135]))))
	pY = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[135]))) = uint8(pY)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = t6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = AB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = AC
	jF = int64(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[136]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	AD = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = AD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cb
	dj = X + 8992
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dj
	dk = X + 8984
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dk
	dl = X + 2768
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dl
	dm = X + 2760
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jF
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = t8
	Fn1279(m, b+5152, l1, b+2912)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = af
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1168)))
	if p0 != 1 {
		goto cj
	}
	oM = *(*float64)(unsafe.Add(a, uint32(X)+1160))
	if base.F64_eq(oM, float64(0)) != 0 {
		oO = oM
		jH = 1
		goto A
	}
cj:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 37
	oN = *(*float64)(unsafe.Add(a, uint32(X)+1160))
	jG = int64(*(*uint8)(unsafe.Add(a, uint32(X)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = jG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = oN
	if jG != 1 {
		goto B
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if t9 != 1 {
		goto B
	}
	AE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_gt(oN, AE) != 0 {
		goto C
	}
ck:
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ug
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 37
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ui
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = af
	jI = int64(*(*uint8)(unsafe.Add(a, uint32(X)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	AG = *(*float64)(unsafe.Add(a, uint32(X)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = AG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	dG = X + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dG
	dH = X + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jI
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = uj
	Fn3806(m, b+5120, b+2864, 85752, 1337336)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 37
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ul
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = af
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(X)+1200)))
	AH = *(*float64)(unsafe.Add(a, uint32(X)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = AH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	es = X + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = es
	et = X + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jJ
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = um
	Fn3806(m, b+4536, b+2848, 96528, 1337408)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	p5 = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[133]))
	gR = gQ + 1
	*(*int32)(unsafe.Add(a, _consts[133])) = gR
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = p5
	p6 = *(*int32)(unsafe.Add(a, _consts[142]))
	if gQ < p6 {
		gV = gR
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = af
	p7 = 0
	gS = *(*int32)(unsafe.Add(a, _consts[133]))
	eu = *(*int32)(unsafe.Add(a, _consts[142]))
	if gS <= eu {
		gT = eu
		goto cm
	}
	ev = eu
cn:
	if ev != 0 {
		goto co
	}
	du = 8
cp:
	if du < gS {
		ev = du
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = du
	gT = du
cm:
	p8 = 0
	p9 = *(*int32)(unsafe.Add(a, _consts[143]))
	gU = Fn1423(m, p9, gT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[143])) = gU
	if gU != 0 {
		goto cq
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	if dF&127 != 67 {
		goto cr
	}
	if dE&127 == 67 {
		goto cs
	}
cr:
	if dF != dE&255 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(gv) != base.I32_trunc_sat_f64_u(gu) {
		goto h
	}
	goto i
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = af
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = t1
	pW = Fn3787(m, b+2944, b+2928)
	a = m.M
	if pW != 0 {
		goto i
	}
	goto h
b7:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = jH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oO
	goto cl
C:
	ue = int64(*(*uint8)(unsafe.Add(a, uint32(X)+1168)))
	AF = *(*float64)(unsafe.Add(a, uint32(X)+1160))
	oO = AF
	jH = ue
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = af
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ud
	p1 = Fn3800(m, b+2896, b+2880)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if p1 != 1 {
		goto ck
	}
	goto C
D:
	qb = *(*int32)(unsafe.Add(a, _consts[143]))
	gW = qb + gV*164 + -164
	gX = b + 2964
	if gX == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	k = es
	l = et
	n = dG
	o = dH
	h = dj
	i = dk
	p = dl
	j = dm
	q = cc
	c = X
	g = bU
	f = cd
	e = ce
	d = af
	gY = 0
	goto v
cq:
	qa = *(*int32)(unsafe.Add(a, _consts[133]))
	gV = qa
	goto D
co:
	du = ev << 1
	goto cp
ct:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fP = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = fP
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	lY = base.I64_extend_i32_u(d2)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = lY
	*(*int64)(unsafe.Add(a, uint32(e))) = fP
	*(*int64)(unsafe.Add(a, uint32(f))) = lY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	em = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = em
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = em
	Bk = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fP
	wP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = wP
	if d2 == 1 {
		de = em
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = wR
	Fn1523(m, b+3944, b+1728)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	Bl = *(*float64)(unsafe.Add(a, uint32(b)+3944))
	de = Bl
cu:
	if base.F64_lt(base.F64_abs(de), float64(9.223372036854776e+18)) == 0 {
		goto cv
	}
	V = N
	ib = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(de))
cw:
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if wS != 1 {
		goto cx
	}
	ic = b + 5032
cy:
	dt = *(*float64)(unsafe.Add(a, uint32(ic)))
	if base.F64_lt(base.F64_abs(dt), float64(9.223372036854776e+18)) == 0 {
		goto cz
	}
	W = J
	id = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dt))
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 1
	pt = base.F64_convert_i32_s(id | ib)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = pt
	rA = 1
	*(*uint8)(unsafe.Add(a, uint32(dn)+4064)) = uint8(rA)
	*(*float64)(unsafe.Add(a, uint32(dn)+4056)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = wW
	Fn3806(m, b+5216, b+1696, 91560, 1338200)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	if uint32(en) <= uint32(b+7424) {
		goto E
	}
	rC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(rC-(b+7424)) < 131073 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn1427(m, b+7424)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
E:
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = uint8(ie)
	lZ = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = lZ
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = uint8(ie)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = wY
	Fn83(m, b+3912, l1, b+1680)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = w0
	Fn3806(m, b+3896, b+1664, 91560, 1340000)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = l4
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	Bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Bm
	w1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = w1
	if uint32(en) <= uint32(b+9472) {
		goto F
	}
	rG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(rG-(b+9472)) < 131073 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn1427(m, b+9472)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
F:
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = uint8(ig)
	l6 = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = l6
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = uint8(ig)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = xb
	Fn81(m, b+3880, l1, b+1648, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = xd
	Fn1317(m, b+3864, l1, b+1568)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(c)+4056)) = em
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*uint8)(unsafe.Add(a, uint32(dn)+4064)) = uint8(d2)
	if uint32(d2) < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3723(m, l1)
	a = m.M
cB:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	xe = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))))
	*(*int64)(unsafe.Add(a, uint32(f))) = xe
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	Bn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = xg
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ef
	Fn2475(m, b+4632, b+1552, b+1536)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = xi
	fQ = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = fQ
	xj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = xj
	*(*int64)(unsafe.Add(a, uint32(e))) = fQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	Bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fQ
	pu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))))
	if fR != 7 {
		goto cC
	}
	if base.I32_trunc_sat_f64_u(pu) == 0 {
		goto cD
	}
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = fR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = pu
	l7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = l7
	l8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = xo
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l7
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = xq
	Fn1099(m, b+3832, l1, b+1520, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	xr = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = xs
	ag = t
	ah = v
	ai = x
	aj = z
	ak = u
	al = w
	am = y
	an = A
	ao = B
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y4
	Fn889(m, b+3304, l1, b+720, b+704)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	ok = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ok
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ek
	ol = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ok
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ol
	Fn227(m, b+3256, l1, b+688, b+672)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	gL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = base.I64_extend_i32_u(fk) & 255
	if 1 < uint32((fk+-1)&255) {
		goto cF
	}
	pK = float64(0)
	if base.F64_gt(gL, pK)|base.F64_lt(gL, pK) == 1 {
		goto G
	}
H:
	sW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(sW)
	*(*int64)(unsafe.Add(a, uint32(c)+3240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
I:
	oq = 37
	*(*int64)(unsafe.Add(a, uint32(f))) = oq
	or = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = or
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	jm = 2
	*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(d))+uint32(_consts[162]))) = uint8(jm)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = uint8(jm)
	*(*int64)(unsafe.Add(a, uint32(e))) = oq
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = or
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+992)))
	gN = *(*float64)(unsafe.Add(a, uint32(c)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = base.I64_extend_i32_u(fl) & 255
	be = c + 992
	bf = c + 984
	if 1 < uint32((fl+-1)&255) {
		goto cG
	}
	pO = float64(0)
	if base.F64_gt(gN, pO)|base.F64_lt(gN, pO) == 1 {
		goto J
	}
	au = bf
	av = be
	aT = ag
	aU = ah
	aV = ai
	aW = aj
	aX = ak
	aY = al
	aZ = am
	a0 = an
	a1 = ao
	aw = W
	ax = V
	a2 = R
	a3 = S
	a4 = T
	a5 = U
	ay = I
	az = H
	aA = D
	aB = G
	aC = E
	aD = F
	aE = C
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = h
	aK = i
	aL = p
	aM = j
	aN = q
	aO = c
	aP = g
	aQ = f
	aR = e
	a6 = d
	goto b
f:
	j2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = j2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = uV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	bK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bK
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	j3 = base.I64_extend_i32_u(g6)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = j3
	gB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))))
	gC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.I64_extend_i32_u(dL)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.I64_extend_i32_u(dK) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = gB
	if dL != 1 {
		goto cH
	}
	c6 = base.B2i32(dK&255 != 1) | base.F64_ne(gC, gB)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	gD = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = base.I64_extend_i32_u(eA) & 255
	if 1 < uint32((eA+-1)&255) {
		goto cI
	}
	o0 = float64(0)
	eB = base.F64_gt(gD, o0) | base.F64_lt(gD, o0) ^ 1
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 2
	gE = base.F64_convert_i32_u(eB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gE
	o1 = float64(0)
	if base.F64_gt(gE, o1)|base.F64_lt(gE, o1) != 0 {
		goto cJ
	}
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if u2 != 1 {
		goto L
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if u3 != 1 {
		goto L
	}
	AV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	AW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	g7 = base.F64_le(AV, AW)
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(g7)
cJ:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = fw
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = u8
	if 1 < uint64(fw+-1) {
		goto cL
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	o3 = float64(0)
	if base.F64_gt(o2, o3)|base.F64_lt(o2, o3) != 1 {
		goto k
	}
	R = K
	S = L
	T = O
	U = P
	goto e
ch:
	qt = 0
	qu = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = qu + -1
	j0 = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = j0
	j1 = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	cf = r
	cg = s
	cy = t
	cz = v
	cA = x
	cB = z
	cC = u
	cD = w
	cE = y
	cF = A
	cG = B
	ch = J
	ci = N
	cH = K
	cI = L
	cJ = O
	cK = P
	cj = Y
	ck = aa
	cl = ac
	cm = ab
	cn = ad
	co = ae
	cp = ap
	bV = k
	bW = l
	bX = n
	bY = o
	cq = h
	cr = i
	cs = p
	ct = j
	cu = q
	cv = c
	cw = g
	bZ = f
	b0 = e
	bR = d
	goto z
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = uq
	Fn1559(m, b+4520, b+2832, 96528, b+2816, 1337480, 1)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = us
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(f))) = jN
	AJ = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = AJ
	if jN != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto c
cM:
	jO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = jO
	jP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = uu
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jO
	Fn1559(m, b+4504, b+2800, 85752, b+2784, 1337552, 1)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uw
	do = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = do
	ux = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ux
	*(*int64)(unsafe.Add(a, uint32(e))) = do
	AK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = 0
	qg = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = uint8(qg)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = AK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e))) = do
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	oP = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = oP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = jQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = oP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(e))) = do
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	uy = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uy
	*(*int64)(unsafe.Add(a, uint32(e))) = do
	*(*int64)(unsafe.Add(a, uint32(f))) = do
	AL = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = AL
	oQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.I64_extend_i32_u(ew)
	dn = g + l1
	*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[126]))) = uint8(ew)
	C = b + 5128
	if uint32(ew) < 3 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3723(m, l1)
	a = m.M
cN:
	dp = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = fv
	*(*int64)(unsafe.Add(a, uint32(f))) = dp
	AM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	gZ = 7
	*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(AM))+2768)) = uint8(gZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	AN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(AN))
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[189]))) = uint8(gZ)
	*(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[190]))) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i))) = fv
	qh = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qh)
	*(*int64)(unsafe.Add(a, uint32(e))) = dp
	jR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(f))) = jR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = d
	oR = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oR
	oS = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = oS
	oT = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = oT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = dp
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	jS = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.I64_extend_i32_u(g0) & jS
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.I64_extend_i32_u(g1) & jS
	D = b + 4992
	E = b + 5008
	F = b + 5040
	if jR == 1 {
		db = oR
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = uA
	Fn1523(m, b+4472, b+2768)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	AO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	db = AO
cO:
	if base.F64_lt(base.F64_abs(db), float64(9.223372036854776e+18)) == 0 {
		goto cP
	}
	G = ab
	g2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
cQ:
	if g0&255 == 1 {
		dc = oS
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = uC
	Fn1523(m, b+4456, b+2752)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	AP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	dc = AP
cR:
	if base.F64_lt(base.F64_abs(dc), float64(9.223372036854776e+18)) == 0 {
		goto cS
	}
	g3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
	H = aa
cT:
	if g1&255 == 1 {
		dd = oT
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = uE
	Fn1523(m, b+4440, b+2736)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	AQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	dd = AQ
cU:
	if base.F64_lt(base.F64_abs(dd), float64(9.223372036854776e+18)) == 0 {
		goto cV
	}
	I = Y
	g4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dd))
cW:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))))
	if ql != 1 {
		goto cX
	}
	AR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	if base.F64_eq(AR, base.F64_convert_i32_s((g4|g3)&g2)) != 0 {
		goto cY
	}
cX:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = bd
	jT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = jT
	jU = 4685328008720941056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn1509(m, b+4424, b+96, b+80, b+64, b+48)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uG
	Fn3692(m, b+32)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto c
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(db)&9223372036854775807 {
		ex = 0
		goto cZ
	}
	oU = float64(4.294967296e+09)
	gw = base.F64_copysign(base.F64_sub(db, base.F64_mul(base.F64_trunc(base.F64_mul(db, float64(2.3283064365386963e-10))), oU)), db)
	if base.F64_lt(gw, float64(0)) != 0 {
		goto c0
	}
	oV = gw
c1:
	ex = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oV))
cZ:
	G = ex
	g2 = ex
	goto cQ
c0:
	oV = base.F64_add(gw, oU)
	goto c1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(dc)&9223372036854775807 {
		ey = 0
		goto c2
	}
	oW = float64(4.294967296e+09)
	gx = base.F64_copysign(base.F64_sub(dc, base.F64_mul(base.F64_trunc(base.F64_mul(dc, float64(2.3283064365386963e-10))), oW)), dc)
	if base.F64_lt(gx, float64(0)) != 0 {
		goto c3
	}
	oX = gx
c4:
	ey = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oX))
c2:
	g3 = ey
	H = ey
	goto cT
c3:
	oX = base.F64_add(gx, oW)
	goto c4
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(dd)&9223372036854775807 {
		ez = 0
		goto c5
	}
	oY = float64(4.294967296e+09)
	gy = base.F64_copysign(base.F64_sub(dd, base.F64_mul(base.F64_trunc(base.F64_mul(dd, float64(2.3283064365386963e-10))), oY)), dd)
	if base.F64_lt(gy, float64(0)) != 0 {
		goto c6
	}
	oZ = gy
c7:
	ez = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oZ))
c5:
	I = ez
	g4 = ez
	goto cW
c6:
	oZ = base.F64_add(gy, oY)
	goto c7
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = uI
	Fn537(m, b+4344, l1, b+2720)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	g5 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = uint8(g5)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = uint8(g5)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 1
	jV = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = jV
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = c7
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = c7
	qp = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = uint8(qp)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e))) = jV
	uJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))))
	*(*int64)(unsafe.Add(a, uint32(f))) = uJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	AS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = AS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c7
	Fn2475(m, b+4968, b+2704, b+2688)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	jW = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = jW
	*(*int64)(unsafe.Add(a, uint32(f))) = jW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	gz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))))
	gA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = base.I64_extend_i32_u(dJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = base.I64_extend_i32_u(dI) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = gz
	if dJ != 1 {
		goto c8
	}
	if dI&255 != 1 {
		goto f
	}
	if base.F64_ne(gA, gz) != 0 {
		goto f
	}
M:
	jX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = jX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	jY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jY
	AT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = AT
	jZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[209]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = jZ
	AU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = AU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jY
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jZ
	Fn539(m, b+4312, l1, b+2640, b+2624, b+2608)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	R = K
	S = L
	T = O
	U = P
	goto e
c8:
	if dJ&127 != 67 {
		goto c9
	}
	if dI&127 == 67 {
		goto da
	}
c9:
	if dJ != dI&255 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(gA) == base.I32_trunc_sat_f64_u(gz) {
		goto M
	}
	goto f
da:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = uP
	qr = Fn3787(m, b+2672, b+2656)
	a = m.M
	if qr == 0 {
		goto f
	}
	goto M
cH:
	if dL&127 != 67 {
		goto db
	}
	if dK&127 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
		uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
		*(*int64)(unsafe.Add(a, uint32(b)+2600)) = uW
		uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
		*(*int64)(unsafe.Add(a, uint32(b)+2592)) = uX
		uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
		*(*int64)(unsafe.Add(a, uint32(b)+2576)) = uY
		uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
		*(*int64)(unsafe.Add(a, uint32(b)+2584)) = uZ
		qv = Fn3787(m, b+2592, b+2576)
		a = m.M
		c6 = base.B2i32(qv == 0)
		goto j
	}
db:
	if dL != dK&255 {
		c6 = 1
		goto j
	}
	c6 = base.B2i32(base.I32_trunc_sat_f64_u(gC) != base.I32_trunc_sat_f64_u(gB))
	goto j
cI:
	if eA&255 == 0 {
		eB = 1
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = u1
	qw = Fn3680(m, b+2560)
	a = m.M
	eB = base.B2i32(qw == 0)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = u7
	qx = Fn3800(m, b+2544, b+2528)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	g7 = base.B2i32(qx < 1)
	goto cK
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	gF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = base.I64_extend_i32_u(eC) & 255
	if 1 < uint32((eC+-1)&255) {
		goto dc
	}
	o4 = float64(0)
	if base.F64_gt(gF, o4)|base.F64_lt(gF, o4) == 1 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wF = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = wF
	wG = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = wG
	Fn3806(m, b+4920, b+1808, 84560, 1338056)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lA
	Fn3806(m, b+4040, b+1792, 135360, 1338128)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	bL = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = bL
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	lD = base.I64_extend_i32_u(hX)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = lD
	if c6 != 0 {
		goto dd
	}
	gG = float64(177248)
de:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = gG
	bM = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	lE = base.I64_extend_i32_u(hY)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = lE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = bM
	lF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gG)) | -536561674354688
	switch g6 + -1 {
	case 0:
		goto df
	default:
	case 3:
		goto dg
	}
dh:
	c8 = P
	fL = j3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bK)) | -2251799813685248
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = fL
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	lL = lK + -1
	if 3 < uint64(lL) {
		goto l
	}
	switch base.I32_wrap_i64(lL) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto di
	}
	lM = base.I64_reinterpret_f64(b2)
	if 18444492273895866367 < uint64(lM) {
		goto dj
	}
	lN = lM
dk:
	dq = O
	fM = lN
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = fM
	switch hX + -1 {
	case 0:
		goto dl
	default:
	case 3:
		goto dm
	}
dn:
	dw = L
	fN = lD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bL)) | -2251799813685248
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = fN
	switch hY + -1 {
	case 0:
		goto do
	default:
	case 3:
		goto dp
	}
dq:
	ee = K
	fO = lE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bM)) | -2251799813685248
S:
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = -536561674195632
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = wM
	Fn2513(m, b+4024, b+1776, b+1760, b+1744, 6, b+3960)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = wO
	R = ee
	S = dw
	T = dq
	U = c8
	goto e
cL:
	if fw == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = va
	qz = Fn3680(m, b+2512)
	a = m.M
	if qz != 0 {
		R = K
		S = L
		T = O
		U = P
		goto e
	}
	goto k
N:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	j4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = j4
	AX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = AX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = j4
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = vd
	Fn3806(m, b+4888, b+2480, 145608, 1337624)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = vf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vg = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = vg
	vh = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = vh
	Fn3806(m, b+4856, b+2464, 84560, 1337696)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = vj
	Fn3806(m, b+4840, b+2448, 135360, 1337768)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if qE != 6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = vl
	Fn1927(m, b+4296, b+2240)
	a = m.M
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	if 1 < uint64(j5+-1) {
		goto ds
	}
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	o6 = float64(0)
	if base.F64_gt(o5, o6)|base.F64_lt(o5, o6) == 1 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wd = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = wd
	we = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = we
	Fn3806(m, b+4808, b+2016, 84560, 1337984)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = wg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 195
	lo = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = lo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = lo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	if c6 != 0 {
		goto dt
	}
	pn = float64(177248)
du:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = pn
	wh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = wh
	Bh = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = Bh
	wi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = wi
	Bi = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = Bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	hP = 72
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(hO<<1)+uint32(_consts[216]))))
	eR = hO * 12
	d0 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[217])))
	rf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[218])))
	if uint32(rf) <= uint32(d0) {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[217]))) = d0 + hQ
	rg = *(*int32)(unsafe.Add(a, _consts[219]))
	*(*uint8)(unsafe.Add(a, uint32(rg+int32(uint32(d0)>>4)))) = uint8(hP)
	bI = d0
dw:
	d1 = g + bI
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bI + 16
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(d1))) = hR
	*(*int64)(unsafe.Add(a, uint32(d1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = wk
	Fn3768(m, bI, hR, b+2000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = wm
	Fn3768(m, bI, 1, b+1984)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = wo
	Fn3768(m, bI, 2, b+1968)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = wq
	Fn3768(m, bI, 3, b+1952)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ws
	Fn3768(m, bI, 4, b+1936)
	a = m.M
	lp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = lp
	lq = 4684705135383805952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = lq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lq
	hS = b + 1920
	b1 = *(*float64)(unsafe.Add(a, uint32(hS)))
	lr = *(*int64)(unsafe.Add(a, uint32(hS)+8))
	ls = lr + -1
	if 3 < uint64(ls) {
		goto m
	}
	switch base.I32_wrap_i64(ls) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto dx
	}
	lt = base.I64_reinterpret_f64(b1)
	if 18444492273895866367 < uint64(lt) {
		goto dy
	}
	lu = lt
dz:
	ed = lu
V:
	rk = *(*int32)(unsafe.Add(a, _consts[122]))
	hW = rk + bI
	*(*int32)(unsafe.Add(a, uint32(hW))) = 6
	if ed == 0 {
		goto dA
	}
	lw = ed
dB:
	*(*int64)(unsafe.Add(a, uint32(hW+40)+16)) = lw
	*(*int32)(unsafe.Add(a, uint32(d1))) = 6
	lx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = lx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = wx
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lx
	Fn1776(m, b+4160, b+1904, b+1888, b+1872)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	Bj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	po = Bj
	ly = wy
dC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ly
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = po
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = wE
	Fn2464(m, b+4984, b+1856, b+1840, b+1824)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	R = K
	S = L
	T = O
	U = P
	goto e
dc:
	if eC&255 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = vc
	qA = Fn3680(m, b+2496)
	a = m.M
	if qA == 0 {
		goto O
	}
	goto N
dr:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kL
	Fn3806(m, b+4728, b+2432, 86128, 1686536)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = vQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vR = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = vR
	vS = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = vS
	Fn3806(m, b+4696, b+2416, 84560, 1686608)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 195
	kM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	if c6 != 0 {
		goto dE
	}
	pf = float64(177248)
dF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = pf
	vT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = vT
	A8 = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = A8
	vU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = vU
	A9 = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = A9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = vW
	dT = b + 2400
	kN = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	kO = kN + -1
	if 3 < uint64(kO) {
		goto W
	}
	switch base.I32_wrap_i64(kO) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto dG
	}
	kP = *(*int64)(unsafe.Add(a, uint32(dT)))
	if 18444492273895866367 < uint64(kP) {
		goto dH
	}
	kQ = kP
dI:
	fE = kQ
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = vY
	dU = b + 2384
	kS = *(*int64)(unsafe.Add(a, uint32(dU)+8))
	kT = kS + -1
	if 3 < uint64(kT) {
		goto Y
	}
	switch base.I32_wrap_i64(kT) {
	default:
	case 1, 2:
		goto Y
	case 3:
		goto dJ
	}
	kU = *(*int64)(unsafe.Add(a, uint32(dU)))
	if 18444492273895866367 < uint64(kU) {
		goto dK
	}
	kV = kU
dL:
	fF = kV
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = v0
	dV = b + 2368
	kX = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	kY = kX + -1
	if 3 < uint64(kY) {
		goto aa
	}
	switch base.I32_wrap_i64(kY) {
	default:
	case 1, 2:
		goto aa
	case 3:
		goto dM
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(dV)))
	if 18444492273895866367 < uint64(kZ) {
		goto dN
	}
	k0 = kZ
dO:
	fG = k0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = v2
	dW = b + 2352
	k2 = *(*int64)(unsafe.Add(a, uint32(dW)+8))
	k3 = k2 + -1
	if 3 < uint64(k3) {
		goto ac
	}
	switch base.I32_wrap_i64(k3) {
	default:
	case 1, 2:
		goto ac
	case 3:
		goto dP
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(dW)))
	if 18444492273895866367 < uint64(k4) {
		goto dQ
	}
	k5 = k4
dR:
	fH = k5
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = v4
	dX = b + 2336
	k7 = *(*int64)(unsafe.Add(a, uint32(dX)+8))
	k8 = k7 + -1
	if 3 < uint64(k8) {
		goto ae
	}
	switch base.I32_wrap_i64(k8) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto dS
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(dX)))
	if 18444492273895866367 < uint64(k9) {
		goto dT
	}
	la = k9
dU:
	fI = la
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = v6
	dY = b + 2320
	lc = *(*int64)(unsafe.Add(a, uint32(dY)+8))
	ld = lc + -1
	if 3 < uint64(ld) {
		goto ag
	}
	switch base.I32_wrap_i64(ld) {
	default:
	case 1, 2:
		goto ag
	case 3:
		goto dV
	}
	le = *(*int64)(unsafe.Add(a, uint32(dY)))
	if 18444492273895866367 < uint64(le) {
		goto dW
	}
	lf = le
dX:
	fJ = lf
ah:
	lh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = lh
	li = 4684705135383805952
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = li
	dZ = b + 2304
	lj = *(*int64)(unsafe.Add(a, uint32(dZ)+8))
	lk = lj + -1
	if 3 < uint64(lk) {
		goto ai
	}
	switch base.I32_wrap_i64(lk) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto dY
	}
	ll = *(*int64)(unsafe.Add(a, uint32(dZ)))
	if 18444492273895866367 < uint64(ll) {
		goto dZ
	}
	lm = ll
d0:
	fK = lm
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = wc
	Fn2513(m, b+4824, b+2288, b+2272, b+2256, 7, b+4072)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	goto dD
T:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = j7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = j7
	Fn3806(m, b+4792, b+2208, 86128, 1337840)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = vp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vq = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = vq
	vr = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = vr
	Fn3806(m, b+4760, b+2192, 84560, 1337912)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = d
	if c6 != 0 {
		goto d1
	}
	o7 = float64(177248)
d2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = o7
	vu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = vu
	AY = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = AY
	vv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = vv
	AZ = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = AZ
	j8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = vx
	dM = b + 2176
	j9 = *(*int64)(unsafe.Add(a, uint32(dM)+8))
	ka = j9 + -1
	if 3 < uint64(ka) {
		goto ak
	}
	switch base.I32_wrap_i64(ka) {
	default:
	case 1, 2:
		goto ak
	case 3:
		goto d3
	}
	kb = *(*int64)(unsafe.Add(a, uint32(dM)))
	if 18444492273895866367 < uint64(kb) {
		goto d4
	}
	kc = kb
d5:
	fx = kc
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = vz
	dN = b + 2160
	ke = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	kf = ke + -1
	if 3 < uint64(kf) {
		goto am
	}
	switch base.I32_wrap_i64(kf) {
	default:
	case 1, 2:
		goto am
	case 3:
		goto d6
	}
	kg = *(*int64)(unsafe.Add(a, uint32(dN)))
	if 18444492273895866367 < uint64(kg) {
		goto d7
	}
	kh = kg
d8:
	fy = kh
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = vB
	dO = b + 2144
	kj = *(*int64)(unsafe.Add(a, uint32(dO)+8))
	kk = kj + -1
	if 3 < uint64(kk) {
		goto ao
	}
	switch base.I32_wrap_i64(kk) {
	default:
	case 1, 2:
		goto ao
	case 3:
		goto d9
	}
	kl = *(*int64)(unsafe.Add(a, uint32(dO)))
	if 18444492273895866367 < uint64(kl) {
		goto ea
	}
	km = kl
eb:
	fz = km
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = vD
	dP = b + 2128
	ko = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	kp = ko + -1
	if 3 < uint64(kp) {
		goto aq
	}
	switch base.I32_wrap_i64(kp) {
	default:
	case 1, 2:
		goto aq
	case 3:
		goto ec
	}
	kq = *(*int64)(unsafe.Add(a, uint32(dP)))
	if 18444492273895866367 < uint64(kq) {
		goto ed
	}
	kr = kq
ee:
	fA = kr
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = vF
	dQ = b + 2112
	kt = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	ku = kt + -1
	if 3 < uint64(ku) {
		goto as
	}
	switch base.I32_wrap_i64(ku) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto ef
	}
	kv = *(*int64)(unsafe.Add(a, uint32(dQ)))
	if 18444492273895866367 < uint64(kv) {
		goto eg
	}
	kw = kv
eh:
	fB = kw
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = vH
	dR = b + 2096
	ky = *(*int64)(unsafe.Add(a, uint32(dR)+8))
	kz = ky + -1
	if 3 < uint64(kz) {
		goto au
	}
	switch base.I32_wrap_i64(kz) {
	default:
	case 1, 2:
		goto au
	case 3:
		goto ei
	}
	kA = *(*int64)(unsafe.Add(a, uint32(dR)))
	if 18444492273895866367 < uint64(kA) {
		goto ej
	}
	kB = kA
ek:
	fC = kB
av:
	kD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = kD
	kE = 4684705135383805952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kE
	dS = b + 2080
	kF = *(*int64)(unsafe.Add(a, uint32(dS)+8))
	kG = kF + -1
	if 3 < uint64(kG) {
		goto aw
	}
	switch base.I32_wrap_i64(kG) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto el
	}
	kH = *(*int64)(unsafe.Add(a, uint32(dS)))
	if 18444492273895866367 < uint64(kH) {
		goto em
	}
	kI = kH
en:
	fD = kI
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = vN
	Fn2513(m, b+4280, b+2064, b+2048, b+2032, 7, b+4208)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	A7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	po = A7
	ly = vO
	goto dC
ds:
	if j5 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = vn
	qF = Fn3680(m, b+2224)
	a = m.M
	if qF == 0 {
		goto U
	}
	goto T
d1:
	o7 = float64(177272)
	goto d2
ay:
	fx = j9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o8)) | -2251799813685248
	goto al
ak:
	A0 = *(*float64)(unsafe.Add(a, uint32(dM)))
	o8 = A0
	goto ay
d3:
	cL = *(*float64)(unsafe.Add(a, uint32(dM)))
	if base.F64_ge(cL, float64(0)) == 0 {
		goto eo
	}
	if base.F64_lt(cL, float64(4.294967296e+09)) != 0 {
		o8 = cL
		goto ay
	}
eo:
	if base.F64_ge(cL, float64(2.251799813685248e+15)) == 0 {
		goto az
	}
	if base.F64_lt(cL, float64(2.251804108652544e+15)) == 0 {
		goto az
	}
	ha = base.I32_trunc_sat_f64_u(base.F64_add(cL, float64(-2.251799813685248e+15)))
ep:
	fx = base.I64_extend_i32_u(ha) | -2212217395085312
	goto al
d4:
	kc = 9221120237041090560
	goto d5
az:
	qI = 0
	g8 = Fn3674(m, qI, 4)
	a = m.M
	qJ = *(*int32)(unsafe.Add(a, _consts[122]))
	eD = g8 + qJ
	kd = base.I64_trunc_sat_f64_u(base.F64_abs(cL))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = kd
	*(*int32)(unsafe.Add(a, uint32(eD))) = base.F64_lt(cL, float64(0))
	if uint64(kd) < 4294967296 {
		goto eq
	}
	g9 = 2
er:
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = g9
	ha = g8
	goto ep
eq:
	g9 = 1
	goto er
aA:
	fy = ke<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o9)) | -2251799813685248
	goto an
am:
	A1 = *(*float64)(unsafe.Add(a, uint32(dN)))
	o9 = A1
	goto aA
d6:
	cM = *(*float64)(unsafe.Add(a, uint32(dN)))
	if base.F64_ge(cM, float64(0)) == 0 {
		goto es
	}
	if base.F64_lt(cM, float64(4.294967296e+09)) != 0 {
		o9 = cM
		goto aA
	}
es:
	if base.F64_ge(cM, float64(2.251799813685248e+15)) == 0 {
		goto aB
	}
	if base.F64_lt(cM, float64(2.251804108652544e+15)) == 0 {
		goto aB
	}
	hd = base.I32_trunc_sat_f64_u(base.F64_add(cM, float64(-2.251799813685248e+15)))
et:
	fy = base.I64_extend_i32_u(hd) | -2212217395085312
	goto an
d7:
	kh = 9221120237041090560
	goto d8
aB:
	qK = 0
	hb = Fn3674(m, qK, 4)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, _consts[122]))
	eE = hb + qL
	ki = base.I64_trunc_sat_f64_u(base.F64_abs(cM))
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = ki
	*(*int32)(unsafe.Add(a, uint32(eE))) = base.F64_lt(cM, float64(0))
	if uint64(ki) < 4294967296 {
		goto eu
	}
	hc = 2
ev:
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = hc
	hd = hb
	goto et
eu:
	hc = 1
	goto ev
aC:
	fz = kj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pa)) | -2251799813685248
	goto ap
ao:
	A2 = *(*float64)(unsafe.Add(a, uint32(dO)))
	pa = A2
	goto aC
d9:
	cN = *(*float64)(unsafe.Add(a, uint32(dO)))
	if base.F64_ge(cN, float64(0)) == 0 {
		goto ew
	}
	if base.F64_lt(cN, float64(4.294967296e+09)) != 0 {
		pa = cN
		goto aC
	}
ew:
	if base.F64_ge(cN, float64(2.251799813685248e+15)) == 0 {
		goto aD
	}
	if base.F64_lt(cN, float64(2.251804108652544e+15)) == 0 {
		goto aD
	}
	hg = base.I32_trunc_sat_f64_u(base.F64_add(cN, float64(-2.251799813685248e+15)))
ex:
	fz = base.I64_extend_i32_u(hg) | -2212217395085312
	goto ap
ea:
	km = 9221120237041090560
	goto eb
aD:
	qM = 0
	he = Fn3674(m, qM, 4)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, _consts[122]))
	eF = he + qN
	kn = base.I64_trunc_sat_f64_u(base.F64_abs(cN))
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = kn
	*(*int32)(unsafe.Add(a, uint32(eF))) = base.F64_lt(cN, float64(0))
	if uint64(kn) < 4294967296 {
		goto ey
	}
	hf = 2
ez:
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = hf
	hg = he
	goto ex
ey:
	hf = 1
	goto ez
aE:
	fA = ko<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pb)) | -2251799813685248
	goto ar
aq:
	A3 = *(*float64)(unsafe.Add(a, uint32(dP)))
	pb = A3
	goto aE
ec:
	cO = *(*float64)(unsafe.Add(a, uint32(dP)))
	if base.F64_ge(cO, float64(0)) == 0 {
		goto eA
	}
	if base.F64_lt(cO, float64(4.294967296e+09)) != 0 {
		pb = cO
		goto aE
	}
eA:
	if base.F64_ge(cO, float64(2.251799813685248e+15)) == 0 {
		goto aF
	}
	if base.F64_lt(cO, float64(2.251804108652544e+15)) == 0 {
		goto aF
	}
	hj = base.I32_trunc_sat_f64_u(base.F64_add(cO, float64(-2.251799813685248e+15)))
eB:
	fA = base.I64_extend_i32_u(hj) | -2212217395085312
	goto ar
ed:
	kr = 9221120237041090560
	goto ee
aF:
	qO = 0
	hh = Fn3674(m, qO, 4)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, _consts[122]))
	eG = hh + qP
	ks = base.I64_trunc_sat_f64_u(base.F64_abs(cO))
	*(*int64)(unsafe.Add(a, uint32(eG)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(eG))) = base.F64_lt(cO, float64(0))
	if uint64(ks) < 4294967296 {
		goto eC
	}
	hi = 2
eD:
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = hi
	hj = hh
	goto eB
eC:
	hi = 1
	goto eD
aG:
	fB = kt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pc)) | -2251799813685248
	goto at
as:
	A4 = *(*float64)(unsafe.Add(a, uint32(dQ)))
	pc = A4
	goto aG
ef:
	cP = *(*float64)(unsafe.Add(a, uint32(dQ)))
	if base.F64_ge(cP, float64(0)) == 0 {
		goto eE
	}
	if base.F64_lt(cP, float64(4.294967296e+09)) != 0 {
		pc = cP
		goto aG
	}
eE:
	if base.F64_ge(cP, float64(2.251799813685248e+15)) == 0 {
		goto aH
	}
	if base.F64_lt(cP, float64(2.251804108652544e+15)) == 0 {
		goto aH
	}
	hm = base.I32_trunc_sat_f64_u(base.F64_add(cP, float64(-2.251799813685248e+15)))
eF:
	fB = base.I64_extend_i32_u(hm) | -2212217395085312
	goto at
eg:
	kw = 9221120237041090560
	goto eh
aH:
	qQ = 0
	hk = Fn3674(m, qQ, 4)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, _consts[122]))
	eH = hk + qR
	kx = base.I64_trunc_sat_f64_u(base.F64_abs(cP))
	*(*int64)(unsafe.Add(a, uint32(eH)+8)) = kx
	*(*int32)(unsafe.Add(a, uint32(eH))) = base.F64_lt(cP, float64(0))
	if uint64(kx) < 4294967296 {
		goto eG
	}
	hl = 2
eH:
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = hl
	hm = hk
	goto eF
eG:
	hl = 1
	goto eH
aI:
	fC = ky<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pd)) | -2251799813685248
	goto av
au:
	A5 = *(*float64)(unsafe.Add(a, uint32(dR)))
	pd = A5
	goto aI
ei:
	cQ = *(*float64)(unsafe.Add(a, uint32(dR)))
	if base.F64_ge(cQ, float64(0)) == 0 {
		goto eI
	}
	if base.F64_lt(cQ, float64(4.294967296e+09)) != 0 {
		pd = cQ
		goto aI
	}
eI:
	if base.F64_ge(cQ, float64(2.251799813685248e+15)) == 0 {
		goto aJ
	}
	if base.F64_lt(cQ, float64(2.251804108652544e+15)) == 0 {
		goto aJ
	}
	hp = base.I32_trunc_sat_f64_u(base.F64_add(cQ, float64(-2.251799813685248e+15)))
eJ:
	fC = base.I64_extend_i32_u(hp) | -2212217395085312
	goto av
ej:
	kB = 9221120237041090560
	goto ek
aJ:
	qS = 0
	hn = Fn3674(m, qS, 4)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, _consts[122]))
	eI = hn + qT
	kC = base.I64_trunc_sat_f64_u(base.F64_abs(cQ))
	*(*int64)(unsafe.Add(a, uint32(eI)+8)) = kC
	*(*int32)(unsafe.Add(a, uint32(eI))) = base.F64_lt(cQ, float64(0))
	if uint64(kC) < 4294967296 {
		goto eK
	}
	ho = 2
eL:
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = ho
	hp = hn
	goto eJ
eK:
	ho = 1
	goto eL
aK:
	fD = kF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pe)) | -2251799813685248
	goto ax
aw:
	A6 = *(*float64)(unsafe.Add(a, uint32(dS)))
	pe = A6
	goto aK
el:
	cR = *(*float64)(unsafe.Add(a, uint32(dS)))
	if base.F64_ge(cR, float64(0)) == 0 {
		goto eM
	}
	if base.F64_lt(cR, float64(4.294967296e+09)) != 0 {
		pe = cR
		goto aK
	}
eM:
	if base.F64_ge(cR, float64(2.251799813685248e+15)) == 0 {
		goto aL
	}
	if base.F64_lt(cR, float64(2.251804108652544e+15)) == 0 {
		goto aL
	}
	hs = base.I32_trunc_sat_f64_u(base.F64_add(cR, float64(-2.251799813685248e+15)))
eN:
	fD = base.I64_extend_i32_u(hs) | -2212217395085312
	goto ax
em:
	kI = 9221120237041090560
	goto en
aL:
	qU = 0
	hq = Fn3674(m, qU, 4)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, _consts[122]))
	eJ = hq + qV
	kJ = base.I64_trunc_sat_f64_u(base.F64_abs(cR))
	*(*int64)(unsafe.Add(a, uint32(eJ)+8)) = kJ
	*(*int32)(unsafe.Add(a, uint32(eJ))) = base.F64_lt(cR, float64(0))
	if uint64(kJ) < 4294967296 {
		goto eO
	}
	hr = 2
eP:
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = hr
	hs = hq
	goto eN
eO:
	hr = 1
	goto eP
dE:
	pf = float64(177272)
	goto dF
aM:
	fE = kN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pg)) | -2251799813685248
	goto X
W:
	Ba = *(*float64)(unsafe.Add(a, uint32(dT)))
	pg = Ba
	goto aM
dG:
	cS = *(*float64)(unsafe.Add(a, uint32(dT)))
	if base.F64_ge(cS, float64(0)) == 0 {
		goto eQ
	}
	if base.F64_lt(cS, float64(4.294967296e+09)) != 0 {
		pg = cS
		goto aM
	}
eQ:
	if base.F64_ge(cS, float64(2.251799813685248e+15)) == 0 {
		goto aN
	}
	if base.F64_lt(cS, float64(2.251804108652544e+15)) == 0 {
		goto aN
	}
	hv = base.I32_trunc_sat_f64_u(base.F64_add(cS, float64(-2.251799813685248e+15)))
eR:
	fE = base.I64_extend_i32_u(hv) | -2212217395085312
	goto X
dH:
	kQ = 9221120237041090560
	goto dI
aN:
	qZ = 0
	ht = Fn3674(m, qZ, 4)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, _consts[122]))
	eK = ht + q0
	kR = base.I64_trunc_sat_f64_u(base.F64_abs(cS))
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = kR
	*(*int32)(unsafe.Add(a, uint32(eK))) = base.F64_lt(cS, float64(0))
	if uint64(kR) < 4294967296 {
		goto eS
	}
	hu = 2
eT:
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = hu
	hv = ht
	goto eR
eS:
	hu = 1
	goto eT
aO:
	fF = kS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ph)) | -2251799813685248
	goto Z
Y:
	Bb = *(*float64)(unsafe.Add(a, uint32(dU)))
	ph = Bb
	goto aO
dJ:
	cT = *(*float64)(unsafe.Add(a, uint32(dU)))
	if base.F64_ge(cT, float64(0)) == 0 {
		goto eU
	}
	if base.F64_lt(cT, float64(4.294967296e+09)) != 0 {
		ph = cT
		goto aO
	}
eU:
	if base.F64_ge(cT, float64(2.251799813685248e+15)) == 0 {
		goto aP
	}
	if base.F64_lt(cT, float64(2.251804108652544e+15)) == 0 {
		goto aP
	}
	hy = base.I32_trunc_sat_f64_u(base.F64_add(cT, float64(-2.251799813685248e+15)))
eV:
	fF = base.I64_extend_i32_u(hy) | -2212217395085312
	goto Z
dK:
	kV = 9221120237041090560
	goto dL
aP:
	q1 = 0
	hw = Fn3674(m, q1, 4)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, _consts[122]))
	eL = hw + q2
	kW = base.I64_trunc_sat_f64_u(base.F64_abs(cT))
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = kW
	*(*int32)(unsafe.Add(a, uint32(eL))) = base.F64_lt(cT, float64(0))
	if uint64(kW) < 4294967296 {
		goto eW
	}
	hx = 2
eX:
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = hx
	hy = hw
	goto eV
eW:
	hx = 1
	goto eX
aQ:
	fG = kX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pi)) | -2251799813685248
	goto ab
aa:
	Bc = *(*float64)(unsafe.Add(a, uint32(dV)))
	pi = Bc
	goto aQ
dM:
	cU = *(*float64)(unsafe.Add(a, uint32(dV)))
	if base.F64_ge(cU, float64(0)) == 0 {
		goto eY
	}
	if base.F64_lt(cU, float64(4.294967296e+09)) != 0 {
		pi = cU
		goto aQ
	}
eY:
	if base.F64_ge(cU, float64(2.251799813685248e+15)) == 0 {
		goto aR
	}
	if base.F64_lt(cU, float64(2.251804108652544e+15)) == 0 {
		goto aR
	}
	hB = base.I32_trunc_sat_f64_u(base.F64_add(cU, float64(-2.251799813685248e+15)))
eZ:
	fG = base.I64_extend_i32_u(hB) | -2212217395085312
	goto ab
dN:
	k0 = 9221120237041090560
	goto dO
aR:
	q3 = 0
	hz = Fn3674(m, q3, 4)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, _consts[122]))
	eM = hz + q4
	k1 = base.I64_trunc_sat_f64_u(base.F64_abs(cU))
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = k1
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.F64_lt(cU, float64(0))
	if uint64(k1) < 4294967296 {
		goto e0
	}
	hA = 2
e1:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = hA
	hB = hz
	goto eZ
e0:
	hA = 1
	goto e1
aS:
	fH = k2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pj)) | -2251799813685248
	goto ad
ac:
	Bd = *(*float64)(unsafe.Add(a, uint32(dW)))
	pj = Bd
	goto aS
dP:
	cV = *(*float64)(unsafe.Add(a, uint32(dW)))
	if base.F64_ge(cV, float64(0)) == 0 {
		goto e2
	}
	if base.F64_lt(cV, float64(4.294967296e+09)) != 0 {
		pj = cV
		goto aS
	}
e2:
	if base.F64_ge(cV, float64(2.251799813685248e+15)) == 0 {
		goto aT
	}
	if base.F64_lt(cV, float64(2.251804108652544e+15)) == 0 {
		goto aT
	}
	hE = base.I32_trunc_sat_f64_u(base.F64_add(cV, float64(-2.251799813685248e+15)))
e3:
	fH = base.I64_extend_i32_u(hE) | -2212217395085312
	goto ad
dQ:
	k5 = 9221120237041090560
	goto dR
aT:
	q5 = 0
	hC = Fn3674(m, q5, 4)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, _consts[122]))
	eN = hC + q6
	k6 = base.I64_trunc_sat_f64_u(base.F64_abs(cV))
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = k6
	*(*int32)(unsafe.Add(a, uint32(eN))) = base.F64_lt(cV, float64(0))
	if uint64(k6) < 4294967296 {
		goto e4
	}
	hD = 2
e5:
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = hD
	hE = hC
	goto e3
e4:
	hD = 1
	goto e5
aU:
	fI = k7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pk)) | -2251799813685248
	goto af
ae:
	Be = *(*float64)(unsafe.Add(a, uint32(dX)))
	pk = Be
	goto aU
dS:
	cW = *(*float64)(unsafe.Add(a, uint32(dX)))
	if base.F64_ge(cW, float64(0)) == 0 {
		goto e6
	}
	if base.F64_lt(cW, float64(4.294967296e+09)) != 0 {
		pk = cW
		goto aU
	}
e6:
	if base.F64_ge(cW, float64(2.251799813685248e+15)) == 0 {
		goto aV
	}
	if base.F64_lt(cW, float64(2.251804108652544e+15)) == 0 {
		goto aV
	}
	hH = base.I32_trunc_sat_f64_u(base.F64_add(cW, float64(-2.251799813685248e+15)))
e7:
	fI = base.I64_extend_i32_u(hH) | -2212217395085312
	goto af
dT:
	la = 9221120237041090560
	goto dU
aV:
	q7 = 0
	hF = Fn3674(m, q7, 4)
	a = m.M
	q8 = *(*int32)(unsafe.Add(a, _consts[122]))
	eO = hF + q8
	lb = base.I64_trunc_sat_f64_u(base.F64_abs(cW))
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = lb
	*(*int32)(unsafe.Add(a, uint32(eO))) = base.F64_lt(cW, float64(0))
	if uint64(lb) < 4294967296 {
		goto e8
	}
	hG = 2
e9:
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = hG
	hH = hF
	goto e7
e8:
	hG = 1
	goto e9
aW:
	fJ = lc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pl)) | -2251799813685248
	goto ah
ag:
	Bf = *(*float64)(unsafe.Add(a, uint32(dY)))
	pl = Bf
	goto aW
dV:
	cX = *(*float64)(unsafe.Add(a, uint32(dY)))
	if base.F64_ge(cX, float64(0)) == 0 {
		goto fa
	}
	if base.F64_lt(cX, float64(4.294967296e+09)) != 0 {
		pl = cX
		goto aW
	}
fa:
	if base.F64_ge(cX, float64(2.251799813685248e+15)) == 0 {
		goto aX
	}
	if base.F64_lt(cX, float64(2.251804108652544e+15)) == 0 {
		goto aX
	}
	hK = base.I32_trunc_sat_f64_u(base.F64_add(cX, float64(-2.251799813685248e+15)))
fb:
	fJ = base.I64_extend_i32_u(hK) | -2212217395085312
	goto ah
dW:
	lf = 9221120237041090560
	goto dX
aX:
	q9 = 0
	hI = Fn3674(m, q9, 4)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, _consts[122]))
	eP = hI + ra
	lg = base.I64_trunc_sat_f64_u(base.F64_abs(cX))
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = lg
	*(*int32)(unsafe.Add(a, uint32(eP))) = base.F64_lt(cX, float64(0))
	if uint64(lg) < 4294967296 {
		goto fc
	}
	hJ = 2
fd:
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = hJ
	hK = hI
	goto fb
fc:
	hJ = 1
	goto fd
aY:
	fK = lj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pm)) | -2251799813685248
	goto aj
ai:
	Bg = *(*float64)(unsafe.Add(a, uint32(dZ)))
	pm = Bg
	goto aY
dY:
	cY = *(*float64)(unsafe.Add(a, uint32(dZ)))
	if base.F64_ge(cY, float64(0)) == 0 {
		goto fe
	}
	if base.F64_lt(cY, float64(4.294967296e+09)) != 0 {
		pm = cY
		goto aY
	}
fe:
	if base.F64_ge(cY, float64(2.251799813685248e+15)) == 0 {
		goto aZ
	}
	if base.F64_lt(cY, float64(2.251804108652544e+15)) == 0 {
		goto aZ
	}
	hN = base.I32_trunc_sat_f64_u(base.F64_add(cY, float64(-2.251799813685248e+15)))
ff:
	fK = base.I64_extend_i32_u(hN) | -2212217395085312
	goto aj
dZ:
	lm = 9221120237041090560
	goto d0
aZ:
	rb = 0
	hL = Fn3674(m, rb, 4)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, _consts[122]))
	eQ = hL + rc
	ln = base.I64_trunc_sat_f64_u(base.F64_abs(cY))
	*(*int64)(unsafe.Add(a, uint32(eQ)+8)) = ln
	*(*int32)(unsafe.Add(a, uint32(eQ))) = base.F64_lt(cY, float64(0))
	if uint64(ln) < 4294967296 {
		goto fg
	}
	hM = 2
fh:
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = hM
	hN = hL
	goto ff
fg:
	hM = 1
	goto fh
dt:
	pn = float64(177272)
	goto du
dv:
	rh = Fn3696(m, hQ, hP)
	a = m.M
	bI = rh
	goto dw
m:
	ed = lr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b1)) | -2251799813685248
	goto V
dx:
	if base.F64_ge(b1, float64(0)) == 0 {
		goto fi
	}
	if base.F64_lt(b1, float64(4.294967296e+09)) != 0 {
		goto m
	}
fi:
	if base.F64_ge(b1, float64(2.251799813685248e+15)) == 0 {
		goto a0
	}
	if base.F64_lt(b1, float64(2.251804108652544e+15)) == 0 {
		goto a0
	}
	hV = base.I32_trunc_sat_f64_u(base.F64_add(b1, float64(-2.251799813685248e+15)))
fj:
	ed = base.I64_extend_i32_u(hV) | -2212217395085312
	goto V
dy:
	lu = 9221120237041090560
	goto dz
a0:
	ri = 0
	hT = Fn3674(m, ri, 4)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, _consts[122]))
	eS = hT + rj
	lv = base.I64_trunc_sat_f64_u(base.F64_abs(b1))
	*(*int64)(unsafe.Add(a, uint32(eS)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(eS))) = base.F64_lt(b1, float64(0))
	if uint64(lv) < 4294967296 {
		goto fk
	}
	hU = 2
fl:
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = hU
	hV = hT
	goto fj
fk:
	hU = 1
	goto fl
dA:
	lw = -2243003720663040
	goto dB
dd:
	gG = float64(177272)
	goto de
dg:
	if base.F64_ge(bK, float64(0)) == 0 {
		goto fm
	}
	if base.F64_lt(bK, float64(4.294967296e+09)) != 0 {
		goto dh
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(bK, float64(2.251799813685248e+15)) == 0 {
		goto a1
	}
	if base.F64_lt(bK, float64(2.251804108652544e+15)) == 0 {
		goto a1
	}
	h1 = base.I32_trunc_sat_f64_u(base.F64_add(bK, float64(-2.251799813685248e+15)))
fn:
	lJ = base.I64_extend_i32_u(h1) | -2212217395085312
	c8 = lJ
	fL = lJ
	goto P
df:
	lG = base.I64_reinterpret_f64(bK)
	if 18444492273895866367 < uint64(lG) {
		goto fo
	}
	lH = lG
fp:
	c8 = P
	fL = lH
	goto P
fo:
	lH = 9221120237041090560
	goto fp
a1:
	rp = 0
	hZ = Fn3674(m, rp, 4)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, _consts[122]))
	eT = hZ + rq
	lI = base.I64_trunc_sat_f64_u(base.F64_abs(bK))
	*(*int64)(unsafe.Add(a, uint32(eT)+8)) = lI
	*(*int32)(unsafe.Add(a, uint32(eT))) = base.F64_lt(bK, float64(0))
	if uint64(lI) < 4294967296 {
		goto fq
	}
	h0 = 2
fr:
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = h0
	h1 = hZ
	goto fn
fq:
	h0 = 1
	goto fr
l:
	dq = O
	fM = lK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b2)) | -2251799813685248
	goto Q
di:
	if base.F64_ge(b2, float64(0)) == 0 {
		goto fs
	}
	if base.F64_lt(b2, float64(4.294967296e+09)) != 0 {
		goto l
	}
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(b2, float64(2.251799813685248e+15)) == 0 {
		goto a2
	}
	if base.F64_lt(b2, float64(2.251804108652544e+15)) == 0 {
		goto a2
	}
	h4 = base.I32_trunc_sat_f64_u(base.F64_add(b2, float64(-2.251799813685248e+15)))
ft:
	lP = base.I64_extend_i32_u(h4) | -2212217395085312
	dq = lP
	fM = lP
	goto Q
dj:
	lN = 9221120237041090560
	goto dk
a2:
	rr = 0
	h2 = Fn3674(m, rr, 4)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, _consts[122]))
	eU = h2 + rs
	lO = base.I64_trunc_sat_f64_u(base.F64_abs(b2))
	*(*int64)(unsafe.Add(a, uint32(eU)+8)) = lO
	*(*int32)(unsafe.Add(a, uint32(eU))) = base.F64_lt(b2, float64(0))
	if uint64(lO) < 4294967296 {
		goto fu
	}
	h3 = 2
fv:
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = h3
	h4 = h2
	goto ft
fu:
	h3 = 1
	goto fv
dm:
	if base.F64_ge(bL, float64(0)) == 0 {
		goto fw
	}
	if base.F64_lt(bL, float64(4.294967296e+09)) != 0 {
		goto dn
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(bL, float64(2.251799813685248e+15)) == 0 {
		goto a3
	}
	if base.F64_lt(bL, float64(2.251804108652544e+15)) == 0 {
		goto a3
	}
	h7 = base.I32_trunc_sat_f64_u(base.F64_add(bL, float64(-2.251799813685248e+15)))
fx:
	lT = base.I64_extend_i32_u(h7) | -2212217395085312
	dw = lT
	fN = lT
	goto R
dl:
	lQ = base.I64_reinterpret_f64(bL)
	if 18444492273895866367 < uint64(lQ) {
		goto fy
	}
	lR = lQ
fz:
	dw = L
	fN = lR
	goto R
fy:
	lR = 9221120237041090560
	goto fz
a3:
	rt = 0
	h5 = Fn3674(m, rt, 4)
	a = m.M
	ru = *(*int32)(unsafe.Add(a, _consts[122]))
	eV = h5 + ru
	lS = base.I64_trunc_sat_f64_u(base.F64_abs(bL))
	*(*int64)(unsafe.Add(a, uint32(eV)+8)) = lS
	*(*int32)(unsafe.Add(a, uint32(eV))) = base.F64_lt(bL, float64(0))
	if uint64(lS) < 4294967296 {
		goto fA
	}
	h6 = 2
fB:
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = h6
	h7 = h5
	goto fx
fA:
	h6 = 1
	goto fB
dp:
	if base.F64_ge(bM, float64(0)) == 0 {
		goto fC
	}
	if base.F64_lt(bM, float64(4.294967296e+09)) != 0 {
		goto dq
	}
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(bM, float64(2.251799813685248e+15)) == 0 {
		goto a4
	}
	if base.F64_lt(bM, float64(2.251804108652544e+15)) == 0 {
		goto a4
	}
	ia = base.I32_trunc_sat_f64_u(base.F64_add(bM, float64(-2.251799813685248e+15)))
fD:
	lX = base.I64_extend_i32_u(ia) | -2212217395085312
	ee = lX
	fO = lX
	goto S
do:
	lU = base.I64_reinterpret_f64(bM)
	if 18444492273895866367 < uint64(lU) {
		goto fE
	}
	lV = lU
fF:
	ee = K
	fO = lV
	goto S
fE:
	lV = 9221120237041090560
	goto fF
a4:
	rv = 0
	h8 = Fn3674(m, rv, 4)
	a = m.M
	rw = *(*int32)(unsafe.Add(a, _consts[122]))
	eW = h8 + rw
	lW = base.I64_trunc_sat_f64_u(base.F64_abs(bM))
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = lW
	*(*int32)(unsafe.Add(a, uint32(eW))) = base.F64_lt(bM, float64(0))
	if uint64(lW) < 4294967296 {
		goto fG
	}
	h9 = 2
fH:
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = h9
	ia = h8
	goto fD
fG:
	h9 = 1
	goto fH
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(de)&9223372036854775807 {
		eX = 0
		goto fI
	}
	pp = float64(4.294967296e+09)
	gH = base.F64_copysign(base.F64_sub(de, base.F64_mul(base.F64_trunc(base.F64_mul(de, float64(2.3283064365386963e-10))), pp)), de)
	if base.F64_lt(gH, float64(0)) != 0 {
		goto fJ
	}
	pq = gH
fK:
	eX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pq))
fI:
	V = eX
	ib = eX
	goto cw
fJ:
	pq = base.F64_add(gH, pp)
	goto fK
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = wU
	Fn1523(m, b+3928, b+1712)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	ic = b + 3928
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(dt)&9223372036854775807 {
		eY = 0
		goto fL
	}
	pr = float64(4.294967296e+09)
	gI = base.F64_copysign(base.F64_sub(dt, base.F64_mul(base.F64_trunc(base.F64_mul(dt, float64(2.3283064365386963e-10))), pr)), dt)
	if base.F64_lt(gI, float64(0)) != 0 {
		goto fM
	}
	ps = gI
fN:
	eY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ps))
fL:
	W = eY
	id = eY
	goto cA
fM:
	ps = base.F64_add(gI, pr)
	goto fN
cD:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	gJ = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = base.I64_extend_i32_u(eZ) & 255
	if 1 < uint32((eZ+-1)&255) {
		goto fO
	}
	pv = float64(0)
	e0 = base.F64_gt(gJ, pv) | base.F64_lt(gJ, pv) ^ 1
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 2
	gK = base.F64_convert_i32_u(e0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gK
	pw = float64(0)
	if base.F64_gt(gK, pw)|base.F64_lt(gK, pw) != 0 {
		goto fP
	}
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if xv != 1 {
		goto a6
	}
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if xw != 1 {
		goto a6
	}
	Bp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	Bq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	ih = base.F64_le(Bp, Bq)
fQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(ih)
fP:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = fS
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xB
	if 1 < uint64(fS+-1) {
		goto fR
	}
	px = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	py = float64(0)
	if base.F64_gt(px, py)|base.F64_lt(px, py) != 1 {
		goto n
	}
	gh = t
	gi = v
	gj = x
	gk = z
	gl = u
	gm = w
	gn = y
	gp = A
	gq = B
a7:
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = y0
	ag = gh
	ah = gi
	ai = gj
	aj = gk
	ak = gl
	al = gm
	am = gn
	an = gp
	ao = gq
	goto cE
fO:
	if eZ&255 == 0 {
		e0 = 1
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = xu
	rM = Fn3680(m, b+1440)
	a = m.M
	e0 = base.B2i32(rM == 0)
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = xA
	rN = Fn3800(m, b+1424, b+1408)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	ih = base.B2i32(rN < 1)
	goto fQ
n:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if 1 < uint64(l9+-1) {
		goto fS
	}
	pz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	pA = float64(0)
	if base.F64_gt(pz, pA)|base.F64_lt(pz, pA) == 1 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yL = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = yL
	yM = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = yM
	Fn3806(m, b+3400, b+800, 84560, 1353536)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gc
	Fn3806(m, b+4904, b+784, 135360, 1353608)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = yO
	nN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = nN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = nN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = d
	bP = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bP
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = bQ
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	nO = base.I64_extend_i32_u(i7)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = nO
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	nP = base.I64_extend_i32_u(i8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = nP
	nQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = -536561674176968
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	nS = nR + -1
	if 3 < uint64(nS) {
		goto o
	}
	switch base.I32_wrap_i64(nS) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto fT
	}
	nT = base.I64_reinterpret_f64(b8)
	if 18444492273895866367 < uint64(nT) {
		goto fU
	}
	nU = nT
fV:
	da = z
	gd = nU
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gd
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	nY = nX + -1
	if 3 < uint64(nY) {
		goto p
	}
	switch base.I32_wrap_i64(nY) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto fW
	}
	nZ = base.I64_reinterpret_f64(b9)
	if 18444492273895866367 < uint64(nZ) {
		goto fX
	}
	n0 = nZ
fY:
	ds = x
	ge = n0
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ge
	switch i7 + -1 {
	case 0:
		goto fZ
	default:
	case 3:
		goto f0
	}
f1:
	dy = v
	gf = nO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bP)) | -2251799813685248
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = gf
	switch i8 + -1 {
	case 0:
		goto f2
	default:
	case 3:
		goto f3
	}
f4:
	ej = t
	gg = nP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bQ)) | -2251799813685248
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = -536561674195656
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = yU
	Fn2513(m, b+3384, b+768, b+752, b+736, 6, b+3320)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	yV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = yW
	ob = ej
	oc = dy
	od = ds
	oe = da
	of = u
	og = w
	oh = y
	oi = A
	oj = B
f5:
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yY
	gh = ob
	gi = oc
	gj = od
	gk = oe
	gl = of
	gm = og
	gn = oh
	gp = oi
	gq = oj
	goto a7
fR:
	if fS == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = xD
	rP = Fn3680(m, b+1392)
	a = m.M
	if rP != 0 {
		gh = t
		gi = v
		gj = x
		gk = z
		gl = u
		gm = w
		gn = y
		gp = A
		gq = B
		goto a7
	}
	goto n
a8:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mb
	Fn3806(m, b+3800, b+1360, 145608, 1353104)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xG = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = xG
	xH = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = xH
	Fn3806(m, b+3784, b+1344, 84560, 1353176)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = mf
	Fn3806(m, b+4872, b+1328, 135360, 1353248)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if rU != 6 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = xJ
	Fn1927(m, b+3768, b+1232)
	a = m.M
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	if 1 < uint64(mg+-1) {
		goto f7
	}
	pB = *(*float64)(unsafe.Add(a, uint32(b)+3768))
	pC = float64(0)
	if base.F64_gt(pB, pC)|base.F64_lt(pB, pC) == 1 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yi = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = yi
	yj = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = yj
	Fn3806(m, b+3600, b+1008, 84560, 1353464)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	yk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = yl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	ym = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ym
	BB = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = BB
	yn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = yn
	BC = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = BC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	iU = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	iV = 72
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(iU<<1)+uint32(_consts[216]))))
	fd = iU * 12
	ea = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[217])))
	sr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[218])))
	if uint32(sr) <= uint32(ea) {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[217]))) = ea + iW
	ss = *(*int32)(unsafe.Add(a, _consts[219]))
	*(*uint8)(unsafe.Add(a, uint32(ss+int32(uint32(ea)>>4)))) = uint8(iV)
	bJ = ea
f9:
	eb = g + bJ
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = bJ + 16
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	*(*int64)(unsafe.Add(a, uint32(eb)+8)) = 6
	nw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = nw
	nx = 4685346425540706304
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nx
	iX = b + 992
	b6 = *(*float64)(unsafe.Add(a, uint32(iX)))
	ny = *(*int64)(unsafe.Add(a, uint32(iX)+8))
	nz = ny + -1
	if 3 < uint64(nz) {
		goto q
	}
	switch base.I32_wrap_i64(nz) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto ga
	}
	nA = base.I64_reinterpret_f64(b6)
	if 18444492273895866367 < uint64(nA) {
		goto gb
	}
	nB = nA
gc:
	eh = nB
bg:
	sw = 0
	sx = *(*int32)(unsafe.Add(a, _consts[122]))
	i1 = sx + bJ
	*(*int32)(unsafe.Add(a, uint32(i1))) = 1
	if eh == 0 {
		goto gd
	}
	nD = eh
ge:
	*(*int64)(unsafe.Add(a, uint32(i1+sw)+16)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = yp
	Fn3768(m, bJ, 1, b+976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = yr
	Fn3768(m, bJ, 2, b+960)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = yt
	Fn3768(m, bJ, 3, b+944)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = yv
	Fn3768(m, bJ, 4, b+928)
	a = m.M
	nE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = nE
	nF = 4684704310750085120
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = nF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nF
	i2 = b + 912
	b7 = *(*float64)(unsafe.Add(a, uint32(i2)))
	nG = *(*int64)(unsafe.Add(a, uint32(i2)+8))
	nH = nG + -1
	if 3 < uint64(nH) {
		goto r
	}
	switch base.I32_wrap_i64(nH) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto gf
	}
	nI = base.I64_reinterpret_f64(b7)
	if 18444492273895866367 < uint64(nI) {
		goto gg
	}
	nJ = nI
gh:
	ei = nJ
bh:
	sA = *(*int32)(unsafe.Add(a, _consts[122]))
	i6 = sA + bJ
	*(*int32)(unsafe.Add(a, uint32(i6))) = 6
	if ei == 0 {
		goto gi
	}
	nL = ei
gj:
	*(*int64)(unsafe.Add(a, uint32(i6+40)+16)) = nL
	*(*int32)(unsafe.Add(a, uint32(eb))) = 6
	nM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = nM
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(bJ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = nM
	Fn1776(m, b+3552, b+896, b+880, b+864)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	yB = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = yC
gk:
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = yE
	f6 = u
	f7 = w
	f8 = y
	f9 = A
	ga = B
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = yK
	Fn2464(m, b+5000, b+848, b+832, b+816)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	ob = t
	oc = v
	od = x
	oe = z
	of = f6
	og = f7
	oh = f8
	oi = f9
	oj = ga
	goto f5
fS:
	if l9 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = xF
	rQ = Fn3680(m, b+1376)
	a = m.M
	if rQ == 0 {
		goto a9
	}
	goto a8
f6:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = m1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = m1
	Fn3806(m, b+3520, b+1312, 86128, 1687328)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = m2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	x7 = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = x7
	x8 = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = x8
	Fn3806(m, b+3504, b+1296, 84560, 1687400)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = f0
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = x9
	bN = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bN
	bO = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = bO
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	m4 = base.I64_extend_i32_u(iD)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = m4
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	m5 = base.I64_extend_i32_u(iE)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = m5
	m6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = m6
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	m7 = f0 + -1
	if 3 < uint64(m7) {
		goto s
	}
	switch base.I32_wrap_i64(m7) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto gm
	}
	m8 = base.I64_reinterpret_f64(b3)
	if 18444492273895866367 < uint64(m8) {
		goto gn
	}
	m9 = m8
gp:
	cx = B
	f1 = m9
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = -536561674176968
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = f1
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	nd = nc + -1
	if 3 < uint64(nd) {
		goto t
	}
	switch base.I32_wrap_i64(nd) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto gq
	}
	ne = base.I64_reinterpret_f64(b4)
	if 18444492273895866367 < uint64(ne) {
		goto gr
	}
	nf = ne
gs:
	c9 = A
	f2 = nf
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = f2
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	nj = ni + -1
	if 3 < uint64(nj) {
		goto u
	}
	switch base.I32_wrap_i64(nj) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto gt
	}
	nk = base.I64_reinterpret_f64(b5)
	if 18444492273895866367 < uint64(nk) {
		goto gu
	}
	nl = nk
gv:
	dr = y
	f3 = nl
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = f3
	switch iD + -1 {
	case 0:
		goto gw
	default:
	case 3:
		goto gx
	}
gy:
	dx = w
	f4 = m4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bN)) | -2251799813685248
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = f4
	switch iE + -1 {
	case 0:
		goto gz
	default:
	case 3:
		goto gA
	}
gB:
	eg = u
	f5 = m5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bO)) | -2251799813685248
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = -536561674195656
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = yf
	Fn2513(m, b+3488, b+1280, b+1264, b+1248, 7, b+3416)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	yg = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = yh
	f6 = eg
	f7 = dx
	f8 = dr
	f9 = c9
	ga = cx
	goto gl
be:
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mi
	Fn3806(m, b+3752, b+1200, 86128, 1353320)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	xM = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = xM
	Br = *(*float64)(unsafe.Add(a, uint32(b)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xN = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = xN
	xO = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = xO
	Fn3806(m, b+3736, b+1184, 84560, 1353392)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = mk
	ml = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ml
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = ml
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = d
	xP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = xP
	Bs = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = Bs
	xQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = xQ
	Bt = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = Bt
	mm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mk
	d3 = b + 1168
	mn = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	mo = mn + -1
	if 3 < uint64(mo) {
		goto bn
	}
	switch base.I32_wrap_i64(mo) {
	default:
	case 1, 2:
		goto bn
	case 3:
		goto gC
	}
	mp = *(*int64)(unsafe.Add(a, uint32(d3)))
	if 18444492273895866367 < uint64(mp) {
		goto gD
	}
	mq = mp
gE:
	fT = mq
bo:
	ms = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ms
	mt = 4685346425540706304
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mt
	d4 = b + 1152
	mu = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	mv = mu + -1
	if 3 < uint64(mv) {
		goto bp
	}
	switch base.I32_wrap_i64(mv) {
	default:
	case 1, 2:
		goto bp
	case 3:
		goto gF
	}
	mw = *(*int64)(unsafe.Add(a, uint32(d4)))
	if 18444492273895866367 < uint64(mw) {
		goto gG
	}
	mx = mw
gH:
	fU = mx
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = xS
	d5 = b + 1136
	mz = *(*int64)(unsafe.Add(a, uint32(d5)+8))
	mA = mz + -1
	if 3 < uint64(mA) {
		goto br
	}
	switch base.I32_wrap_i64(mA) {
	default:
	case 1, 2:
		goto br
	case 3:
		goto gI
	}
	mB = *(*int64)(unsafe.Add(a, uint32(d5)))
	if 18444492273895866367 < uint64(mB) {
		goto gJ
	}
	mC = mB
gK:
	fV = mC
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = xU
	d6 = b + 1120
	mE = *(*int64)(unsafe.Add(a, uint32(d6)+8))
	mF = mE + -1
	if 3 < uint64(mF) {
		goto bt
	}
	switch base.I32_wrap_i64(mF) {
	default:
	case 1, 2:
		goto bt
	case 3:
		goto gL
	}
	mG = *(*int64)(unsafe.Add(a, uint32(d6)))
	if 18444492273895866367 < uint64(mG) {
		goto gM
	}
	mH = mG
gN:
	fW = mH
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = xW
	d7 = b + 1104
	mJ = *(*int64)(unsafe.Add(a, uint32(d7)+8))
	mK = mJ + -1
	if 3 < uint64(mK) {
		goto bv
	}
	switch base.I32_wrap_i64(mK) {
	default:
	case 1, 2:
		goto bv
	case 3:
		goto gO
	}
	mL = *(*int64)(unsafe.Add(a, uint32(d7)))
	if 18444492273895866367 < uint64(mL) {
		goto gP
	}
	mM = mL
gQ:
	fX = mM
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = xY
	d8 = b + 1088
	mO = *(*int64)(unsafe.Add(a, uint32(d8)+8))
	mP = mO + -1
	if 3 < uint64(mP) {
		goto bx
	}
	switch base.I32_wrap_i64(mP) {
	default:
	case 1, 2:
		goto bx
	case 3:
		goto gR
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(d8)))
	if 18444492273895866367 < uint64(mQ) {
		goto gS
	}
	mR = mQ
gT:
	fY = mR
by:
	mT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = mT
	mU = 4684704310750085120
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mU
	d9 = b + 1072
	mV = *(*int64)(unsafe.Add(a, uint32(d9)+8))
	mW = mV + -1
	if 3 < uint64(mW) {
		goto bz
	}
	switch base.I32_wrap_i64(mW) {
	default:
	case 1, 2:
		goto bz
	case 3:
		goto gU
	}
	mX = *(*int64)(unsafe.Add(a, uint32(d9)))
	if 18444492273895866367 < uint64(mX) {
		goto gV
	}
	mY = mX
gW:
	fZ = mY
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = x4
	Fn2513(m, b+3720, b+1056, b+1040, b+1024, 7, b+3648)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = x6
	goto gk
f7:
	if mg == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	xK = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = xL
	rV = Fn3680(m, b+1216)
	a = m.M
	if rV == 0 {
		goto bf
	}
	goto be
bB:
	fT = mn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pD)) | -2251799813685248
	goto bo
bn:
	Bu = *(*float64)(unsafe.Add(a, uint32(d3)))
	pD = Bu
	goto bB
gC:
	cZ = *(*float64)(unsafe.Add(a, uint32(d3)))
	if base.F64_ge(cZ, float64(0)) == 0 {
		goto gX
	}
	if base.F64_lt(cZ, float64(4.294967296e+09)) != 0 {
		pD = cZ
		goto bB
	}
gX:
	if base.F64_ge(cZ, float64(2.251799813685248e+15)) == 0 {
		goto bC
	}
	if base.F64_lt(cZ, float64(2.251804108652544e+15)) == 0 {
		goto bC
	}
	ik = base.I32_trunc_sat_f64_u(base.F64_add(cZ, float64(-2.251799813685248e+15)))
gY:
	fT = base.I64_extend_i32_u(ik) | -2212217395085312
	goto bo
gD:
	mq = 9221120237041090560
	goto gE
bC:
	rY = 0
	ii = Fn3674(m, rY, 4)
	a = m.M
	rZ = *(*int32)(unsafe.Add(a, _consts[122]))
	e1 = ii + rZ
	mr = base.I64_trunc_sat_f64_u(base.F64_abs(cZ))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = mr
	*(*int32)(unsafe.Add(a, uint32(e1))) = base.F64_lt(cZ, float64(0))
	if uint64(mr) < 4294967296 {
		goto gZ
	}
	ij = 2
g0:
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = ij
	ik = ii
	goto gY
gZ:
	ij = 1
	goto g0
bD:
	fU = mu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pE)) | -2251799813685248
	goto bq
bp:
	Bv = *(*float64)(unsafe.Add(a, uint32(d4)))
	pE = Bv
	goto bD
gF:
	c0 = *(*float64)(unsafe.Add(a, uint32(d4)))
	if base.F64_ge(c0, float64(0)) == 0 {
		goto g1
	}
	if base.F64_lt(c0, float64(4.294967296e+09)) != 0 {
		pE = c0
		goto bD
	}
g1:
	if base.F64_ge(c0, float64(2.251799813685248e+15)) == 0 {
		goto bE
	}
	if base.F64_lt(c0, float64(2.251804108652544e+15)) == 0 {
		goto bE
	}
	in = base.I32_trunc_sat_f64_u(base.F64_add(c0, float64(-2.251799813685248e+15)))
g2:
	fU = base.I64_extend_i32_u(in) | -2212217395085312
	goto bq
gG:
	mx = 9221120237041090560
	goto gH
bE:
	r0 = 0
	il = Fn3674(m, r0, 4)
	a = m.M
	r1 = *(*int32)(unsafe.Add(a, _consts[122]))
	e2 = il + r1
	my = base.I64_trunc_sat_f64_u(base.F64_abs(c0))
	*(*int64)(unsafe.Add(a, uint32(e2)+8)) = my
	*(*int32)(unsafe.Add(a, uint32(e2))) = base.F64_lt(c0, float64(0))
	if uint64(my) < 4294967296 {
		goto g3
	}
	im = 2
g4:
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = im
	in = il
	goto g2
g3:
	im = 1
	goto g4
bF:
	fV = mz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pF)) | -2251799813685248
	goto bs
br:
	Bw = *(*float64)(unsafe.Add(a, uint32(d5)))
	pF = Bw
	goto bF
gI:
	c1 = *(*float64)(unsafe.Add(a, uint32(d5)))
	if base.F64_ge(c1, float64(0)) == 0 {
		goto g5
	}
	if base.F64_lt(c1, float64(4.294967296e+09)) != 0 {
		pF = c1
		goto bF
	}
g5:
	if base.F64_ge(c1, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(c1, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	iq = base.I32_trunc_sat_f64_u(base.F64_add(c1, float64(-2.251799813685248e+15)))
g6:
	fV = base.I64_extend_i32_u(iq) | -2212217395085312
	goto bs
gJ:
	mC = 9221120237041090560
	goto gK
bG:
	r2 = 0
	io = Fn3674(m, r2, 4)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, _consts[122]))
	e3 = io + r3
	mD = base.I64_trunc_sat_f64_u(base.F64_abs(c1))
	*(*int64)(unsafe.Add(a, uint32(e3)+8)) = mD
	*(*int32)(unsafe.Add(a, uint32(e3))) = base.F64_lt(c1, float64(0))
	if uint64(mD) < 4294967296 {
		goto g7
	}
	ip = 2
g8:
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = ip
	iq = io
	goto g6
g7:
	ip = 1
	goto g8
bH:
	fW = mE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pG)) | -2251799813685248
	goto bu
bt:
	Bx = *(*float64)(unsafe.Add(a, uint32(d6)))
	pG = Bx
	goto bH
gL:
	c2 = *(*float64)(unsafe.Add(a, uint32(d6)))
	if base.F64_ge(c2, float64(0)) == 0 {
		goto g9
	}
	if base.F64_lt(c2, float64(4.294967296e+09)) != 0 {
		pG = c2
		goto bH
	}
g9:
	if base.F64_ge(c2, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(c2, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	it = base.I32_trunc_sat_f64_u(base.F64_add(c2, float64(-2.251799813685248e+15)))
ha:
	fW = base.I64_extend_i32_u(it) | -2212217395085312
	goto bu
gM:
	mH = 9221120237041090560
	goto gN
bI:
	r4 = 0
	ir = Fn3674(m, r4, 4)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, _consts[122]))
	e4 = ir + r5
	mI = base.I64_trunc_sat_f64_u(base.F64_abs(c2))
	*(*int64)(unsafe.Add(a, uint32(e4)+8)) = mI
	*(*int32)(unsafe.Add(a, uint32(e4))) = base.F64_lt(c2, float64(0))
	if uint64(mI) < 4294967296 {
		goto hb
	}
	is = 2
hc:
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = is
	it = ir
	goto ha
hb:
	is = 1
	goto hc
bJ:
	fX = mJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pH)) | -2251799813685248
	goto bw
bv:
	By = *(*float64)(unsafe.Add(a, uint32(d7)))
	pH = By
	goto bJ
gO:
	c3 = *(*float64)(unsafe.Add(a, uint32(d7)))
	if base.F64_ge(c3, float64(0)) == 0 {
		goto hd
	}
	if base.F64_lt(c3, float64(4.294967296e+09)) != 0 {
		pH = c3
		goto bJ
	}
hd:
	if base.F64_ge(c3, float64(2.251799813685248e+15)) == 0 {
		goto bK
	}
	if base.F64_lt(c3, float64(2.251804108652544e+15)) == 0 {
		goto bK
	}
	iw = base.I32_trunc_sat_f64_u(base.F64_add(c3, float64(-2.251799813685248e+15)))
he:
	fX = base.I64_extend_i32_u(iw) | -2212217395085312
	goto bw
gP:
	mM = 9221120237041090560
	goto gQ
bK:
	r6 = 0
	iu = Fn3674(m, r6, 4)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, _consts[122]))
	e5 = iu + r7
	mN = base.I64_trunc_sat_f64_u(base.F64_abs(c3))
	*(*int64)(unsafe.Add(a, uint32(e5)+8)) = mN
	*(*int32)(unsafe.Add(a, uint32(e5))) = base.F64_lt(c3, float64(0))
	if uint64(mN) < 4294967296 {
		goto hf
	}
	iv = 2
hg:
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = iv
	iw = iu
	goto he
hf:
	iv = 1
	goto hg
bL:
	fY = mO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pI)) | -2251799813685248
	goto by
bx:
	Bz = *(*float64)(unsafe.Add(a, uint32(d8)))
	pI = Bz
	goto bL
gR:
	c4 = *(*float64)(unsafe.Add(a, uint32(d8)))
	if base.F64_ge(c4, float64(0)) == 0 {
		goto hh
	}
	if base.F64_lt(c4, float64(4.294967296e+09)) != 0 {
		pI = c4
		goto bL
	}
hh:
	if base.F64_ge(c4, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(c4, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	iz = base.I32_trunc_sat_f64_u(base.F64_add(c4, float64(-2.251799813685248e+15)))
hi:
	fY = base.I64_extend_i32_u(iz) | -2212217395085312
	goto by
gS:
	mR = 9221120237041090560
	goto gT
bM:
	r8 = 0
	ix = Fn3674(m, r8, 4)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, _consts[122]))
	e6 = ix + r9
	mS = base.I64_trunc_sat_f64_u(base.F64_abs(c4))
	*(*int64)(unsafe.Add(a, uint32(e6)+8)) = mS
	*(*int32)(unsafe.Add(a, uint32(e6))) = base.F64_lt(c4, float64(0))
	if uint64(mS) < 4294967296 {
		goto hj
	}
	iy = 2
hk:
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = iy
	iz = ix
	goto hi
hj:
	iy = 1
	goto hk
bN:
	fZ = mV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(pJ)) | -2251799813685248
	goto bA
bz:
	BA = *(*float64)(unsafe.Add(a, uint32(d9)))
	pJ = BA
	goto bN
gU:
	c5 = *(*float64)(unsafe.Add(a, uint32(d9)))
	if base.F64_ge(c5, float64(0)) == 0 {
		goto hl
	}
	if base.F64_lt(c5, float64(4.294967296e+09)) != 0 {
		pJ = c5
		goto bN
	}
hl:
	if base.F64_ge(c5, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(c5, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	iC = base.I32_trunc_sat_f64_u(base.F64_add(c5, float64(-2.251799813685248e+15)))
hm:
	fZ = base.I64_extend_i32_u(iC) | -2212217395085312
	goto bA
gV:
	mY = 9221120237041090560
	goto gW
bO:
	sa = 0
	iA = Fn3674(m, sa, 4)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, _consts[122]))
	e7 = iA + sb
	mZ = base.I64_trunc_sat_f64_u(base.F64_abs(c5))
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = mZ
	*(*int32)(unsafe.Add(a, uint32(e7))) = base.F64_lt(c5, float64(0))
	if uint64(mZ) < 4294967296 {
		goto hn
	}
	iB = 2
ho:
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = iB
	iC = iA
	goto hm
hn:
	iB = 1
	goto ho
s:
	cx = B
	f1 = f0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b3)) | -2251799813685248
	goto bi
gm:
	if base.F64_ge(b3, float64(0)) == 0 {
		goto hp
	}
	if base.F64_lt(b3, float64(4.294967296e+09)) != 0 {
		goto s
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(b3, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(b3, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	iH = base.I32_trunc_sat_f64_u(base.F64_add(b3, float64(-2.251799813685248e+15)))
hq:
	nb = base.I64_extend_i32_u(iH) | -2212217395085312
	cx = nb
	f1 = nb
	goto bi
gn:
	m9 = 9221120237041090560
	goto gp
bP:
	sf = 0
	iF = Fn3674(m, sf, 4)
	a = m.M
	sg = *(*int32)(unsafe.Add(a, _consts[122]))
	e8 = iF + sg
	na = base.I64_trunc_sat_f64_u(base.F64_abs(b3))
	*(*int64)(unsafe.Add(a, uint32(e8)+8)) = na
	*(*int32)(unsafe.Add(a, uint32(e8))) = base.F64_lt(b3, float64(0))
	if uint64(na) < 4294967296 {
		goto hr
	}
	iG = 2
hs:
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = iG
	iH = iF
	goto hq
hr:
	iG = 1
	goto hs
t:
	c9 = A
	f2 = nc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b4)) | -2251799813685248
	goto bj
gq:
	if base.F64_ge(b4, float64(0)) == 0 {
		goto ht
	}
	if base.F64_lt(b4, float64(4.294967296e+09)) != 0 {
		goto t
	}
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(b4, float64(2.251799813685248e+15)) == 0 {
		goto bQ
	}
	if base.F64_lt(b4, float64(2.251804108652544e+15)) == 0 {
		goto bQ
	}
	iK = base.I32_trunc_sat_f64_u(base.F64_add(b4, float64(-2.251799813685248e+15)))
hu:
	nh = base.I64_extend_i32_u(iK) | -2212217395085312
	c9 = nh
	f2 = nh
	goto bj
gr:
	nf = 9221120237041090560
	goto gs
bQ:
	sh = 0
	iI = Fn3674(m, sh, 4)
	a = m.M
	si = *(*int32)(unsafe.Add(a, _consts[122]))
	e9 = iI + si
	ng = base.I64_trunc_sat_f64_u(base.F64_abs(b4))
	*(*int64)(unsafe.Add(a, uint32(e9)+8)) = ng
	*(*int32)(unsafe.Add(a, uint32(e9))) = base.F64_lt(b4, float64(0))
	if uint64(ng) < 4294967296 {
		goto hv
	}
	iJ = 2
hw:
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = iJ
	iK = iI
	goto hu
hv:
	iJ = 1
	goto hw
u:
	dr = y
	f3 = ni<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b5)) | -2251799813685248
	goto bk
gt:
	if base.F64_ge(b5, float64(0)) == 0 {
		goto hx
	}
	if base.F64_lt(b5, float64(4.294967296e+09)) != 0 {
		goto u
	}
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(b5, float64(2.251799813685248e+15)) == 0 {
		goto bR
	}
	if base.F64_lt(b5, float64(2.251804108652544e+15)) == 0 {
		goto bR
	}
	iN = base.I32_trunc_sat_f64_u(base.F64_add(b5, float64(-2.251799813685248e+15)))
hy:
	nn = base.I64_extend_i32_u(iN) | -2212217395085312
	dr = nn
	f3 = nn
	goto bk
gu:
	nl = 9221120237041090560
	goto gv
bR:
	sj = 0
	iL = Fn3674(m, sj, 4)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, _consts[122]))
	fa = iL + sk
	nm = base.I64_trunc_sat_f64_u(base.F64_abs(b5))
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = nm
	*(*int32)(unsafe.Add(a, uint32(fa))) = base.F64_lt(b5, float64(0))
	if uint64(nm) < 4294967296 {
		goto hz
	}
	iM = 2
hA:
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = iM
	iN = iL
	goto hy
hz:
	iM = 1
	goto hA
gx:
	if base.F64_ge(bN, float64(0)) == 0 {
		goto hB
	}
	if base.F64_lt(bN, float64(4.294967296e+09)) != 0 {
		goto gy
	}
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(bN, float64(2.251799813685248e+15)) == 0 {
		goto bS
	}
	if base.F64_lt(bN, float64(2.251804108652544e+15)) == 0 {
		goto bS
	}
	iQ = base.I32_trunc_sat_f64_u(base.F64_add(bN, float64(-2.251799813685248e+15)))
hC:
	nr = base.I64_extend_i32_u(iQ) | -2212217395085312
	dx = nr
	f4 = nr
	goto bl
gw:
	no = base.I64_reinterpret_f64(bN)
	if 18444492273895866367 < uint64(no) {
		goto hD
	}
	np = no
hE:
	dx = w
	f4 = np
	goto bl
hD:
	np = 9221120237041090560
	goto hE
bS:
	sl = 0
	iO = Fn3674(m, sl, 4)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, _consts[122]))
	fb = iO + sm
	nq = base.I64_trunc_sat_f64_u(base.F64_abs(bN))
	*(*int64)(unsafe.Add(a, uint32(fb)+8)) = nq
	*(*int32)(unsafe.Add(a, uint32(fb))) = base.F64_lt(bN, float64(0))
	if uint64(nq) < 4294967296 {
		goto hF
	}
	iP = 2
hG:
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = iP
	iQ = iO
	goto hC
hF:
	iP = 1
	goto hG
gA:
	if base.F64_ge(bO, float64(0)) == 0 {
		goto hH
	}
	if base.F64_lt(bO, float64(4.294967296e+09)) != 0 {
		goto gB
	}
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(bO, float64(2.251799813685248e+15)) == 0 {
		goto bT
	}
	if base.F64_lt(bO, float64(2.251804108652544e+15)) == 0 {
		goto bT
	}
	iT = base.I32_trunc_sat_f64_u(base.F64_add(bO, float64(-2.251799813685248e+15)))
hI:
	nv = base.I64_extend_i32_u(iT) | -2212217395085312
	eg = nv
	f5 = nv
	goto bm
gz:
	ns = base.I64_reinterpret_f64(bO)
	if 18444492273895866367 < uint64(ns) {
		goto hJ
	}
	nt = ns
hK:
	eg = u
	f5 = nt
	goto bm
hJ:
	nt = 9221120237041090560
	goto hK
bT:
	sn = 0
	iR = Fn3674(m, sn, 4)
	a = m.M
	so = *(*int32)(unsafe.Add(a, _consts[122]))
	fc = iR + so
	nu = base.I64_trunc_sat_f64_u(base.F64_abs(bO))
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = nu
	*(*int32)(unsafe.Add(a, uint32(fc))) = base.F64_lt(bO, float64(0))
	if uint64(nu) < 4294967296 {
		goto hL
	}
	iS = 2
hM:
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = iS
	iT = iR
	goto hI
hL:
	iS = 1
	goto hM
f8:
	st = Fn3696(m, iW, iV)
	a = m.M
	bJ = st
	goto f9
q:
	eh = ny<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b6)) | -2251799813685248
	goto bg
ga:
	if base.F64_ge(b6, float64(0)) == 0 {
		goto hN
	}
	if base.F64_lt(b6, float64(4.294967296e+09)) != 0 {
		goto q
	}
hN:
	if base.F64_ge(b6, float64(2.251799813685248e+15)) == 0 {
		goto bU
	}
	if base.F64_lt(b6, float64(2.251804108652544e+15)) == 0 {
		goto bU
	}
	i0 = base.I32_trunc_sat_f64_u(base.F64_add(b6, float64(-2.251799813685248e+15)))
hO:
	eh = base.I64_extend_i32_u(i0) | -2212217395085312
	goto bg
gb:
	nB = 9221120237041090560
	goto gc
bU:
	su = 0
	iY = Fn3674(m, su, 4)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, _consts[122]))
	fe = iY + sv
	nC = base.I64_trunc_sat_f64_u(base.F64_abs(b6))
	*(*int64)(unsafe.Add(a, uint32(fe)+8)) = nC
	*(*int32)(unsafe.Add(a, uint32(fe))) = base.F64_lt(b6, float64(0))
	if uint64(nC) < 4294967296 {
		goto hP
	}
	iZ = 2
hQ:
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = iZ
	i0 = iY
	goto hO
hP:
	iZ = 1
	goto hQ
gd:
	nD = -2243003720663040
	goto ge
r:
	ei = nG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b7)) | -2251799813685248
	goto bh
gf:
	if base.F64_ge(b7, float64(0)) == 0 {
		goto hR
	}
	if base.F64_lt(b7, float64(4.294967296e+09)) != 0 {
		goto r
	}
hR:
	if base.F64_ge(b7, float64(2.251799813685248e+15)) == 0 {
		goto bV
	}
	if base.F64_lt(b7, float64(2.251804108652544e+15)) == 0 {
		goto bV
	}
	i5 = base.I32_trunc_sat_f64_u(base.F64_add(b7, float64(-2.251799813685248e+15)))
hS:
	ei = base.I64_extend_i32_u(i5) | -2212217395085312
	goto bh
gg:
	nJ = 9221120237041090560
	goto gh
bV:
	sy = 0
	i3 = Fn3674(m, sy, 4)
	a = m.M
	sz = *(*int32)(unsafe.Add(a, _consts[122]))
	ff = i3 + sz
	nK = base.I64_trunc_sat_f64_u(base.F64_abs(b7))
	*(*int64)(unsafe.Add(a, uint32(ff)+8)) = nK
	*(*int32)(unsafe.Add(a, uint32(ff))) = base.F64_lt(b7, float64(0))
	if uint64(nK) < 4294967296 {
		goto hT
	}
	i4 = 2
hU:
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = i4
	i5 = i3
	goto hS
hT:
	i4 = 1
	goto hU
gi:
	nL = -2243003720663040
	goto gj
o:
	da = z
	gd = nR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b8)) | -2251799813685248
	goto ba
fT:
	if base.F64_ge(b8, float64(0)) == 0 {
		goto hV
	}
	if base.F64_lt(b8, float64(4.294967296e+09)) != 0 {
		goto o
	}
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(b8, float64(2.251799813685248e+15)) == 0 {
		goto bW
	}
	if base.F64_lt(b8, float64(2.251804108652544e+15)) == 0 {
		goto bW
	}
	jb = base.I32_trunc_sat_f64_u(base.F64_add(b8, float64(-2.251799813685248e+15)))
hW:
	nW = base.I64_extend_i32_u(jb) | -2212217395085312
	da = nW
	gd = nW
	goto ba
fU:
	nU = 9221120237041090560
	goto fV
bW:
	sF = 0
	i9 = Fn3674(m, sF, 4)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, _consts[122]))
	fg = i9 + sG
	nV = base.I64_trunc_sat_f64_u(base.F64_abs(b8))
	*(*int64)(unsafe.Add(a, uint32(fg)+8)) = nV
	*(*int32)(unsafe.Add(a, uint32(fg))) = base.F64_lt(b8, float64(0))
	if uint64(nV) < 4294967296 {
		goto hX
	}
	ja = 2
hY:
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = ja
	jb = i9
	goto hW
hX:
	ja = 1
	goto hY
p:
	ds = x
	ge = nX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b9)) | -2251799813685248
	goto bb
fW:
	if base.F64_ge(b9, float64(0)) == 0 {
		goto hZ
	}
	if base.F64_lt(b9, float64(4.294967296e+09)) != 0 {
		goto p
	}
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(b9, float64(2.251799813685248e+15)) == 0 {
		goto bX
	}
	if base.F64_lt(b9, float64(2.251804108652544e+15)) == 0 {
		goto bX
	}
	je = base.I32_trunc_sat_f64_u(base.F64_add(b9, float64(-2.251799813685248e+15)))
h0:
	n2 = base.I64_extend_i32_u(je) | -2212217395085312
	ds = n2
	ge = n2
	goto bb
fX:
	n0 = 9221120237041090560
	goto fY
bX:
	sH = 0
	jc = Fn3674(m, sH, 4)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, _consts[122]))
	fh = jc + sI
	n1 = base.I64_trunc_sat_f64_u(base.F64_abs(b9))
	*(*int64)(unsafe.Add(a, uint32(fh)+8)) = n1
	*(*int32)(unsafe.Add(a, uint32(fh))) = base.F64_lt(b9, float64(0))
	if uint64(n1) < 4294967296 {
		goto h1
	}
	jd = 2
h2:
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = jd
	je = jc
	goto h0
h1:
	jd = 1
	goto h2
f0:
	if base.F64_ge(bP, float64(0)) == 0 {
		goto h3
	}
	if base.F64_lt(bP, float64(4.294967296e+09)) != 0 {
		goto f1
	}
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(bP, float64(2.251799813685248e+15)) == 0 {
		goto bY
	}
	if base.F64_lt(bP, float64(2.251804108652544e+15)) == 0 {
		goto bY
	}
	jh = base.I32_trunc_sat_f64_u(base.F64_add(bP, float64(-2.251799813685248e+15)))
h4:
	n6 = base.I64_extend_i32_u(jh) | -2212217395085312
	dy = n6
	gf = n6
	goto bc
fZ:
	n3 = base.I64_reinterpret_f64(bP)
	if 18444492273895866367 < uint64(n3) {
		goto h5
	}
	n4 = n3
h6:
	dy = v
	gf = n4
	goto bc
h5:
	n4 = 9221120237041090560
	goto h6
bY:
	sJ = 0
	jf = Fn3674(m, sJ, 4)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, _consts[122]))
	fi = jf + sK
	n5 = base.I64_trunc_sat_f64_u(base.F64_abs(bP))
	*(*int64)(unsafe.Add(a, uint32(fi)+8)) = n5
	*(*int32)(unsafe.Add(a, uint32(fi))) = base.F64_lt(bP, float64(0))
	if uint64(n5) < 4294967296 {
		goto h7
	}
	jg = 2
h8:
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = jg
	jh = jf
	goto h4
h7:
	jg = 1
	goto h8
f3:
	if base.F64_ge(bQ, float64(0)) == 0 {
		goto h9
	}
	if base.F64_lt(bQ, float64(4.294967296e+09)) != 0 {
		goto f4
	}
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	if base.F64_ge(bQ, float64(2.251799813685248e+15)) == 0 {
		goto bZ
	}
	if base.F64_lt(bQ, float64(2.251804108652544e+15)) == 0 {
		goto bZ
	}
	jk = base.I32_trunc_sat_f64_u(base.F64_add(bQ, float64(-2.251799813685248e+15)))
ia:
	oa = base.I64_extend_i32_u(jk) | -2212217395085312
	ej = oa
	gg = oa
	goto bd
f2:
	n7 = base.I64_reinterpret_f64(bQ)
	if 18444492273895866367 < uint64(n7) {
		goto ib
	}
	n8 = n7
ic:
	ej = t
	gg = n8
	goto bd
ib:
	n8 = 9221120237041090560
	goto ic
bZ:
	sL = 0
	ji = Fn3674(m, sL, 4)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, _consts[122]))
	fj = ji + sM
	n9 = base.I64_trunc_sat_f64_u(base.F64_abs(bQ))
	*(*int64)(unsafe.Add(a, uint32(fj)+8)) = n9
	*(*int32)(unsafe.Add(a, uint32(fj))) = base.F64_lt(bQ, float64(0))
	if uint64(n9) < 4294967296 {
		goto id
	}
	jj = 2
ie:
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = jj
	jk = ji
	goto ia
id:
	jj = 1
	goto ie
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	gM = *(*float64)(unsafe.Add(a, uint32(c)+3256))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3264)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = base.I64_extend_i32_u(ec)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = gM
	pL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if om != 1 {
		goto ig
	}
	if ec != 1 {
		goto g
	}
	if base.F64_ne(pL, gM) != 0 {
		goto g
	}
b0:
	on = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3248)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = on
	BD = *(*float64)(unsafe.Add(a, uint32(c)+3240))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = BD
	if on != 1 {
		goto ih
	}
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = zc
ii:
	pM = *(*float64)(unsafe.Add(a, uint32(b)+3240))
	sT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(sT)
	pN = base.F64_add(pM, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+3240)) = pN
	oo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = oo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = pM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = pN
	goto I
cF:
	if fk&255 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y6
	sQ = Fn3680(m, b+656)
	a = m.M
	if sQ == 0 {
		goto H
	}
	goto G
g:
	sU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(sU)
	*(*int64)(unsafe.Add(a, uint32(c)+3240)) = 0
	BE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(c)+3256)) = BE
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(c)+3264)) = uint8(zf)
	op = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = op
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = op
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	sV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if uint32(sV) < 3 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Fn3723(m, l1)
	a = m.M
ij:
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = zh
	goto I
ig:
	jl = base.I32_wrap_i64(om)
	if jl&-129 != 67 {
		goto ik
	}
	if ec&127 == 67 {
		goto il
	}
ik:
	if jl != ec {
		goto g
	}
	if base.I32_trunc_sat_f64_u(pL) == base.I32_trunc_sat_f64_u(gM) {
		goto b0
	}
	goto g
il:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = za
	sR = Fn3787(m, b+640, b+624)
	a = m.M
	if sR == 0 {
		goto g
	}
	goto b0
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ze
	Fn1514(m, b+3240, b+608)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	goto ii
J:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	os = int64(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = os
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bf
	BF = *(*float64)(unsafe.Add(a, uint32(bf)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = BF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = os
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = zk
	Fn3806(m, b+3224, b+576, 177744, 1353680)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ot
	zl = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = zl
	jn = base.I32_wrap_i64(ot)
	if jn != 33 {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = zn
	Fn1896(m, b+3208, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	zo = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = zp
	sZ = Fn3786(m, b+544, 26696, 8)
	a = m.M
	gO = base.F64_convert_i32_s(sZ)
in:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gO
	if base.F64_eq(gO, float64(0)) != 0 {
		au = bf
		av = be
		aT = ag
		aU = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		aZ = am
		a0 = an
		a1 = ao
		aw = W
		ax = V
		a2 = R
		a3 = S
		a4 = T
		a5 = U
		ay = I
		az = H
		aA = D
		aB = G
		aC = E
		aD = F
		aE = C
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = h
		aK = i
		aL = p
		aM = j
		aN = q
		aO = c
		aP = g
		aQ = f
		aR = e
		a6 = d
		goto b
	}
	s0 = 0
	jo = *(*int32)(unsafe.Add(a, _consts[133]))
	jp = jo + 1
	*(*int32)(unsafe.Add(a, _consts[133])) = jp
	s1 = *(*int32)(unsafe.Add(a, _consts[142]))
	if jo < s1 {
		jt = jp
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	s2 = 0
	jq = *(*int32)(unsafe.Add(a, _consts[133]))
	fm = *(*int32)(unsafe.Add(a, _consts[142]))
	if jq <= fm {
		jr = fm
		goto io
	}
	fn = fm
ip:
	if fn != 0 {
		goto iq
	}
	dv = 8
ir:
	if dv < jq {
		fn = dv
		goto ip
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = dv
	jr = dv
io:
	s3 = 0
	s4 = *(*int32)(unsafe.Add(a, _consts[143]))
	js = Fn1423(m, s4, jr*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[143])) = js
	if js != 0 {
		goto is
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	if fl&255 == 0 {
		au = bf
		av = be
		aT = ag
		aU = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		aZ = am
		a0 = an
		a1 = ao
		aw = W
		ax = V
		a2 = R
		a3 = S
		a4 = T
		a5 = U
		ay = I
		az = H
		aA = D
		aB = G
		aC = E
		aD = F
		aE = C
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = h
		aK = i
		aL = p
		aM = j
		aN = q
		aO = c
		aP = g
		aQ = f
		aR = e
		a6 = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = zj
	sX = Fn3680(m, b+592)
	a = m.M
	if sX == 0 {
		au = bf
		av = be
		aT = ag
		aU = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		aZ = am
		a0 = an
		a1 = ao
		aw = W
		ax = V
		a2 = R
		a3 = S
		a4 = T
		a5 = U
		ay = I
		az = H
		aA = D
		aB = G
		aC = E
		aD = F
		aE = C
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = h
		aK = i
		aL = p
		aM = j
		aN = q
		aO = c
		aP = g
		aQ = f
		aR = e
		a6 = d
		goto b
	}
	goto J
im:
	if jn == 6 {
		goto it
	}
	pP = float64(0)
iu:
	gO = pP
	goto in
it:
	pP = float64(1)
	goto iu
b1:
	s6 = *(*int32)(unsafe.Add(a, _consts[143]))
	ju = s6 + jt*164 + -164
	jv = b + 2964
	if jv == 0 {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(ju)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ju))) = jv
	a7 = bf
	a8 = be
	bv = ag
	bw = ah
	bx = ai
	by = aj
	bz = ak
	bA = al
	bB = am
	bC = an
	bD = ao
	bg = W
	bh = V
	bE = R
	bF = S
	bG = T
	bH = U
	bi = I
	bj = H
	a9 = D
	bk = G
	ba = E
	bb = F
	as = C
	bl = k
	bm = l
	bn = n
	bo = o
	bp = h
	bq = i
	br = p
	bs = j
	bt = q
	aq = c
	bc = g
	at = f
	bu = e
	ar = d
	jw = 0
	goto w
is:
	s5 = *(*int32)(unsafe.Add(a, _consts[133]))
	jt = s5
	goto b1
iq:
	dv = fn << 1
	goto ir
iv:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	tb = 0
	zC = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = zC
	zD = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = zD
	*(*int64)(unsafe.Add(a, uint32(at))) = 37
	tc = *(*int32)(unsafe.Add(a, _consts[133]))
	jx = -1
	*(*int32)(unsafe.Add(a, _consts[133])) = tc + jx
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1040)))
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(fo) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ar
	BI = *(*float64)(unsafe.Add(a, uint32(aq)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = BI
	if 1 < uint32((fo+jx)&255) {
		goto iw
	}
	pQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	pR = float64(0)
	if base.F64_gt(pQ, pR)|base.F64_lt(pQ, pR) == 1 {
		au = a7
		av = a8
		aT = bv
		aU = bw
		aV = bx
		aW = by
		aX = bz
		aY = bA
		aZ = bB
		a0 = bC
		a1 = bD
		aw = bg
		ax = bh
		a2 = bE
		a3 = bF
		a4 = bG
		a5 = bH
		ay = bi
		az = bj
		aA = a9
		aB = bk
		aC = ba
		aD = bb
		aE = as
		aF = bl
		aG = bm
		aH = bn
		aI = bo
		aJ = bp
		aK = bq
		aL = br
		aM = bs
		aN = bt
		aO = aq
		aP = bc
		aQ = at
		aR = bu
		a6 = ar
		goto b
	}
b2:
	*(*int64)(unsafe.Add(a, uint32(bb))) = 37
	*(*int64)(unsafe.Add(a, uint32(aq)+1032)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ar
	te = 2
	*(*uint8)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(ar))+1040)) = uint8(te)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ar
	zG = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = zG
	zH = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = zH
	Fn3806(m, b+5016, b+512, 84560, 1353824)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ox
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ox
	Fn3806(m, b+3160, b+496, 84576, 1353896)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = gr
	oy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = oy
	oz = 4684361812878032896
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = oz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gs
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = zJ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = oy
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = zL
	Fn2469(m, b+3128, b+480, b+464, b+448, b+432)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	au = a7
	av = a8
	aT = bv
	aU = bw
	aV = bx
	aW = by
	aX = bz
	aY = bA
	aZ = bB
	a0 = bC
	a1 = bD
	aw = bg
	ax = bh
	a2 = bE
	a3 = bF
	a4 = bG
	a5 = bH
	ay = bi
	az = bj
	aA = a9
	aB = bk
	aC = ba
	aD = bb
	aE = as
	aF = bl
	aG = bm
	aH = bn
	aI = bo
	aJ = bp
	aK = bq
	aL = br
	aM = bs
	aN = bt
	aO = aq
	aP = bc
	aQ = at
	aR = bu
	a6 = ar
	goto b
iw:
	if fo&255 == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ar
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = zF
	td = Fn3680(m, b+528)
	a = m.M
	if td != 0 {
		au = a7
		av = a8
		aT = bv
		aU = bw
		aV = bx
		aW = by
		aX = bz
		aY = bA
		aZ = bB
		a0 = bC
		a1 = bD
		aw = bg
		ax = bh
		a2 = bE
		a3 = bF
		a4 = bG
		a5 = bH
		ay = bi
		az = bj
		aA = a9
		aB = bk
		aC = ba
		aD = bb
		aE = as
		aF = bl
		aG = bm
		aH = bn
		aI = bo
		aJ = bp
		aK = bq
		aL = br
		aM = bs
		aN = bt
		aO = aq
		aP = bc
		aQ = at
		aR = bu
		a6 = ar
		goto b
	}
	goto b2
cf:
	oD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = oD
	oE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = oE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a6
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = zP
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oD
	Fn1559(m, b+3080, b+304, 172256, b+288, 1354112, 1)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = zR
	oF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = oF
	oG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = oG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a6
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = zT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oF
	Fn1559(m, b+3048, b+272, 177288, b+256, 1354184, 1)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	tn = 0
	to = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = to + -1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 4607182418800017408
	oH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = oH
	BJ = *(*float64)(unsafe.Add(a, uint32(b)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = BJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = oH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 2
	cf = au
	cg = av
	cy = aT
	cz = aU
	cA = aV
	cB = aW
	cC = aX
	cD = aY
	cE = aZ
	cF = a0
	cG = a1
	ch = aw
	ci = ax
	cH = a2
	cI = a3
	cJ = a4
	cK = a5
	cj = ay
	ck = az
	cl = aA
	cm = aB
	cn = aC
	co = aD
	cp = aE
	bV = aF
	bW = aG
	bX = aH
	bY = aI
	cq = aJ
	cr = aK
	cs = aL
	ct = aM
	cu = aN
	cv = aO
	cw = aP
	bZ = aQ
	b0 = aR
	bR = a6
	goto z
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = zX
	Fn1559(m, b+3000, b+240, 96528, b+224, 1354256, 1)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	zY = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = zZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bR
	oJ = int64(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = oJ
	BL = *(*float64)(unsafe.Add(a, uint32(bY)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = BL
	if oJ != 0 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	Fn3694(m, 42, 85048)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	goto c
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z3
	Fn1559(m, b+2984, b+208, 85752, b+192, 1354328, 1)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = z5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z9
	Fn1316(m, b+2968, l1, b+176, b+160)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	tu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if tu != 1 {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Ab
	Fn3692(m, b+112)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	goto c
iy:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	oK = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if tw != 2 {
		goto ca
	}
	if oK == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Af
	fp = b + 144
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if fq < 6 {
		goto b3
	}
	if fq&2147483519 == 67 {
		goto b3
	}
	BM = *(*float64)(unsafe.Add(a, uint32(fp)))
	if base.B2i32(fq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(BM) != 0) != 0 {
		fr = fp
		goto iz
	}
b3:
	fr = b + 128
iz:
	Ag = *(*int64)(unsafe.Add(a, uint32(fr)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ah
	goto d
cc:
	jy = int32(Ai)
	m.G0 = b
	jz = *(*int32)(unsafe.Add(a, uint32(jy+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = b + 2964
	jB = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if jB == 0 {
		goto b4
	}
	if jA == 0 {
		goto b4
	}
	ty = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ty == jA {
		goto iA
	}
	ft = 0
iB:
	if ft != 0 {
		BN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		tz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		tA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		tB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		tC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		tD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		tE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		tF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		tG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		tH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		tI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		tJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		tK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		tL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		tM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		tN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		tO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		tP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		tQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		tR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		tS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		tT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		tU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		tV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		tW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		gP = ft
		r = tV
		s = tW
		t = Av
		v = Au
		x = At
		z = As
		u = Ar
		w = Aq
		y = Ap
		A = Ao
		B = An
		J = tU
		N = tT
		K = Am
		L = Al
		O = Ak
		P = Aj
		Y = tS
		aa = tR
		ac = tP
		ab = tQ
		ad = tO
		ae = tN
		ap = tM
		bS = tL
		bT = tK
		ca = tJ
		cb = tI
		df = tH
		dg = tG
		dh = tF
		di = tE
		dz = tD
		dA = tC
		dB = tB
		dC = tA
		dD = tz
		el = BN
		eo = jz
		goto b5
	}
	Fn21(m, fs, jz)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	base.Wasm_trap_unreachable()
	for {
	}
iA:
	ft = jB
	goto iB
cb:
	oL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oL
	*(*int64)(unsafe.Add(a, uint32(l0))) = oL
	goto d
}
