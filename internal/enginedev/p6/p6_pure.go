package p6

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p5"
	"unsafe"
)

func Fn1315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aH, ob, b, t, h0, e, d, f, g, i, j, k, l, n, o, p int32
	var r, s, u, v, w, dT, B, z, G, R, S, T, U, V, W, X int32
	var ab, ad, c4, eO, fh, fi, fS, oc, od, oe, q, c, fj, fk, of, og int32
	var fl, fm, oh, oi, fn, fo, oj, ok, fp, ag, ol, fq, fr, fs, h1, ae int32
	var dU, fT, om, fU, on, oo, h2, op, fV, oq, or, os, ot, ou, ov, ow int32
	var ox, h3, h4, oy, h5, oz, fW, h6, h7, oA, h8, oB, fX, h9, ia, oC int32
	var ib, oD, fY, ic, id, oE, ie, oF, fZ, ig, ih, oG, ii, oH, f0, ij int32
	var ik, oI, oJ, oK, oL, il, im, oM, oN, in, oO, f1, io, ip, oP, iq int32
	var oQ, f2, ir, is, oR, it, oS, f3, iu, iv, oT, iw, oU, f4, ix, iy int32
	var oV, iz, oW, f5, iA, iB, oX, oY, iC, iD, iE, f6, ft, oZ, o0, o1 int32
	var dV, fu, iF, o2, o3, o4, o5, iG, iH, o6, iI, o7, f7, iJ, iK, o8 int32
	var iL, o9, f8, iM, iN, pa, iO, pb, f9, iP, iQ, pc, iR, pd, ga, iS int32
	var iT, pe, iU, pf, gb, iV, iW, pg, fv, fw, iX, ph, iY, gc, ah, aE int32
	var pi, pj, aF, pk, cs, pl, gd, aQ, bq, br, bs, bt, bu, bv, pm, ge int32
	var bx, iZ, pn, po, pp, i0, gf, i1, i2, bC, pq, pr, ps, pt, pu, i3 int32
	var gg, i4, i5, gh, gi, pv, gj, i6, gk, gl, gm, eg, gn, i7, pw, px int32
	var py, pz, dL, dO, pA, i8, dP, pB, pC, pD, pE, pF, gp, es, et, pG int32
	var pH, e0, i9, pI, gq, pJ, ja, jb, pK, pL, jc, gr, gs, e1, jd, pM int32
	var pN, je, pO, jf, pP, jg, jh, ct, bQ, cu, cv, cw, eu, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, bF, cI, bz, ai, cJ, ji, dR, pQ int32
	var pR, pS, pT, pU, jj, gt, ev, jk, fx, jl, pV, fy, jm, pW, pX, pY int32
	var pZ, p0, jn, gu, p1, p2, p3, gv, p4, p5, p6, p7, p8, p9, qa, fz int32
	var fA, c9, da, db, dc, dd, de, eh, df, dg, dh, di, c5, dj, dk, dl int32
	var dm, dn, do, c6, dp, bR, by, dq, gw, qb, qc, jo, qd, qe, ew, qf int32
	var ei, ej, qg, eA, eB, qh, eP, qi, qj, qk, ql, qm, jp, jq, qn, qo int32
	var jr, gx, gy, e2, js, qp, qq, jt, qr, ju, qs, jv, jw, bG, bK, bL int32
	var bM, bN, bS, bT, bU, bV, bW, bX, e3, bY, bZ, b0, b1, bD, b2, b3 int32
	var b4, bE, b5, b6, b7, b8, bH, b9, bI, gz, dM, qt, jx, fB, dW, qu int32
	var qv, qw, qx, qy, gA, eQ, eC, qz, qA, qB, jy, qC, qD, qE, qF, qG int32
	var dX, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, eD, qS, qT, jz int32
	var fC, qU, qV, qW, qX, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var aI, jA, a2, a3, a4, aJ, a5, aK, aL, aM, a6, aN, aO, aB, a7, az int32
	var af, aA, e4, jB, a8, qY, jC, qZ, jD, jE, jF, gB, fD, q0, q1, q2 int32
	var q3, e5, q4, jG, fE, jH, dS, q5, q6, q7, q8, q9, jI, gC, eR, eE int32
	var jJ, gD, ra, rb, rc, jK, rd, re, rf, rg, ek, rh, ri, jL, rj, rk int32
	var rl, rm, c3, rn, gE, dN, jM, jN, ro, rp, rq, rr, jO, gF, dY, jP int32
	var rs, gG, eF, jQ, rt, fF, jR, ru, rv, rw, gH, rx, ry, rz, e6, rA int32
	var rB, rC, rD, jS, jT, gI, jU, jV, rE, gJ, rF, rG, rH, rI, rJ, rK int32
	var rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0 int32
	var r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd int32
	var dK, x, D, H, K, O, Y, E, I, L, P, Z, C, F, J, N int64
	var Q, A, se, sf, sg, sh, jW, si, sj, sk, sl, jX, sm, sn, so, sp int64
	var gK, fG, fH, jY, sq, jZ, gL, fI, sr, ss, st, su, sv, sw, sx, sy int64
	var sz, sA, sB, sC, gM, sD, sE, sF, sG, sH, j0, sI, sJ, sK, sL, sM int64
	var sN, sO, sP, sQ, j1, sR, sS, j2, j3, sT, sU, sV, sW, j4, j5, j6 int64
	var j7, j8, j9, ka, kb, ex, gN, kc, kd, ke, kf, eG, gO, kg, kh, ki int64
	var kj, eS, gP, kk, kl, km, kn, e7, gQ, ko, kp, kq, kr, fJ, gR, ks int64
	var sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, kt, ta, tb int64
	var gS, ku, tc, td, gT, kv, kw, kx, ky, kz, kA, kB, ey, gU, kC, kD int64
	var kE, kF, eH, gV, kG, kH, kI, kJ, eT, gW, kK, kL, kM, kN, e8, gX int64
	var kO, kP, kQ, kR, fK, gY, te, tf, tg, th, ti, tj, tk, tl, tm, tn int64
	var gZ, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC int64
	var kS, tD, tE, tF, tG, tH, tI, kT, kU, kV, kW, kX, kY, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, tJ, tK, tL, tM, tN, tO, tP, tQ, kZ int64
	var k0, k1, k2, ha, k3, tR, k4, k5, k6, k7, k8, k9, la, lb, ez, hb int64
	var lc, ld, le, lf, eI, hc, lg, lh, li, lj, eU, hd, lk, ll, lm, ln int64
	var e9, he, lo, lp, lq, lr, fL, hf, tS, tT, tU, tV, tW, tX, tY, tZ int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ls int64
	var t0, t1, t2, t3, lt, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, lu, lv, hg, fa, lw, t4, fM, t5, lx, t6, t7, t8 int64
	var t9, ly, ua, ub, lz, uc, ud, ue, hh, uf, ug, uh, ui, uj, uk, ul int64
	var um, un, uo, up, uq, lA, eV, hi, ur, us, lB, lC, ut, uu, hj, lD int64
	var lE, lF, uv, uw, lG, lH, ux, uy, hk, lI, dr, uz, uA, lJ, uB, uC int64
	var uD, uE, uF, uG, uH, uI, lK, uJ, uK, lL, uL, lM, uM, uN, uO, uP int64
	var uQ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5 int64
	var lN, u6, u7, lO, u8, u9, va, vb, lP, vc, vd, ve, vf, lQ, vg, vh int64
	var vi, lR, lS, vj, vk, vl, lT, lU, vm, vn, vo, vp, vq, vr, lV, lW int64
	var hl, hm, lX, lY, vs, vt, vu, vv, lZ, l4, l5, vw, vx, vy, hn, ho int64
	var l6, vz, vA, vB, vC, vD, vE, vF, vG, vH, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, vI, vJ, vK, vL, l7, l8 int64
	var vM, vN, vO, l9, ma, vP, vQ, vR, mb, mc, md, me, vS, vT, vU, vV int64
	var vW, vX, vY, mf, mg, mh, vZ, v0, v1, v2, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, v3, v4, mi, mj, mk, v5 int64
	var v6, v7, v8, v9, hp, wa, wb, wc, wd, we, ml, eJ, wf, wg, wh, wi int64
	var wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, mm, wx int64
	var wy, mn, wz, wA, wB, wC, wD, mo, mp, mq, mr, wE, wF, wG, wH, wI int64
	var wJ, wK, wL, wM, wN, wO, wP, wQ, wR, ms, mt, dQ, wS, wT, wU, wV int64
	var wW, wX, wY, wZ, mu, w0, w1, mv, w2, w3, w4, w5, w6, w7, mw, w8 int64
	var w9, xa, xb, xc, xd, xe, xf, aD, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, mx, my, hq, xg, mz, mA, xh, xi, xj int64
	var xk, xl, hr, xm, xn, xo, xp, xq, xr, eK, xs, xt, xu, xv, xw, xx int64
	var xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, mB, mC, xL int64
	var mD, xM, xN, xO, xP, xQ, mE, mF, fN, xR, xS, xT, xU, mG, xV, xW int64
	var xX, xY, xZ, x0, x1, x2, x3, mH, mI, x4, x5, x6, x7, x8, x9, ya int64
	var yb, yc, yd, mJ, mK, ye, yf, yg, yh, yi, yj, hs, yk, yl, ym, yn int64
	var yo, mL, mM, yp, yq, yr, ys, mN, yt, yu, yv, yw, mO, mP, mQ, mR int64
	var mS, yx, yy, yz, yA, yB, yC, yD, yE, yF, mT, fO, mU, yG, yH, yI int64
	var yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY int64
	var mV int64
	var fP, y, aa, ac, fQ, ht, hu, h, hv, hw, hx, hy, bA, yZ, y0, y1 float64
	var y2, y3, bB, hz, hA, hB, mW, hC, mX, y4, y5, mY, mZ, hD, m0, y6 float64
	var m1, m2, hE, ee, el, em, y7, m3, m4, en, eo, m5, m6, ep, m7, y8 float64
	var y9, m8, za, m9, na, eq, ef, hF, er, fb, fc, nb, nc, nd, ne, zb float64
	var zc, aG, zd, ze, zf, zg, nf, hG, bo, zh, eL, ng, hH, nh, ni, nj float64
	var fR, nk, hI, hJ, eW, nl, hK, nm, nn, no, np, eX, nq, hL, nr, hM float64
	var fd, fe, ns, nt, nu, hN, nv, c7, nw, zi, zj, nx, ny, hO, nz, zk float64
	var nA, hP, c0, c1, c2, bw, eY, nB, hQ, nC, nD, hR, nE, hS, nF, zl float64
	var zm, nG, nH, zn, nI, nJ, nK, nL, nM, zo, zp, dI, c8, dJ, bO, zq float64
	var nN, nO, zr, zs, zt, zu, zv, cq, bP, cr, bJ, nP, zw, nQ, zx, hT float64
	var zy, ff, zz, nR, zA, zB, aC, bp, aP, ay, nS, nT, zC, zD, zE, zF float64
	var nU, nV, zG, nW, zH, zI, hU, zJ, fg, zK, zL, nX, zM, nY, nZ, zN float64
	var eM, n0, hV, n1, n2, hW, eZ, n3, hX, n4, zO, eN, n5, hY, n6, hZ float64
	var n7, zP, n8, n9, zQ, zR, oa, zS, zT, zU, zV, zW float64
	_, _, _, _, _, _, _, _, _, _, _, _ = ph, pJ, pL, pM, pZ, p9, qm, qo, qp, qu, qO, qQ
	aH = 0
	dK = 0
	fP = float64(0)
	ob = m.G0
	b = ob - 7552
	m.G0 = b
	t = b + 4840
	h0 = -1
	e = aH
	d = aH
	f = aH
	g = aH
	i = aH
	j = aH
	k = aH
	l = aH
	n = aH
	o = aH
	p = aH
	r = aH
	s = aH
	u = aH
	v = aH
	w = aH
	x = dK
	y = fP
	dT = aH
	B = aH
	z = aH
	G = aH
	R = aH
	S = aH
	aa = fP
	T = aH
	U = aH
	V = aH
	W = aH
	X = aH
	ab = aH
	ac = fP
	ad = aH
	D = dK
	H = dK
	K = dK
	O = dK
	Y = dK
	E = dK
	I = dK
	L = dK
	P = dK
	Z = dK
	C = dK
	F = dK
	J = dK
	N = dK
	Q = dK
	c4 = aH
	eO = aH
	fh = aH
	fi = aH
	fQ = fP
	fS = aH
aX:
	switch h0 + -1 {
	case 0:
		ct = r
		bQ = s
		cu = u
		cv = v
		cw = w
		cK = x
		c0 = y
		eu = dT
		cx = B
		cy = z
		cz = G
		cA = R
		cB = S
		c1 = aa
		cC = T
		cD = U
		cE = V
		cF = W
		cG = X
		cH = ab
		c2 = ac
		bF = ad
		cL = D
		cM = H
		cN = K
		cO = O
		cP = Y
		cQ = E
		cR = I
		cS = L
		cT = P
		cU = Z
		cV = C
		cW = F
		cX = J
		cY = N
		cZ = Q
		cI = c4
		bz = eO
		ai = fh
		cJ = fi
		bw = fQ
		ji = fS
		goto M
	case 1:
		bG = j
		bK = k
		bL = l
		bM = n
		bN = o
		bS = p
		bT = r
		bU = s
		bV = u
		bW = v
		bX = w
		ca = x
		cq = y
		e3 = dT
		bY = B
		bZ = z
		b0 = G
		b1 = R
		bD = S
		bP = aa
		b2 = T
		b3 = U
		b4 = V
		bE = W
		b5 = X
		b6 = ab
		cr = ac
		b7 = ad
		cb = D
		cc = H
		cd = K
		ce = O
		cf = Y
		cg = E
		ch = I
		ci = L
		cj = P
		ck = Z
		cl = C
		cm = F
		cn = J
		co = N
		cp = Q
		b8 = c4
		bH = eO
		b9 = fh
		bI = fi
		bJ = fQ
		gz = fS
		goto N
	default:
	}
	if 33030144 <= uint32(b+4864) {
		goto O
	}
	oc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(oc-(b+4864)) < 131073 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	od = dT & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(od)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = fi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = fQ
	Fn1427(m, b+4864)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
O:
	A = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = A
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	c = q + l1
	ht = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	hu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.I64_extend_i32_u(fk)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = base.I64_extend_i32_u(fj) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ht
	h = base.F64_convert_i32_u(l1)
	if fk != 1 {
		goto aY
	}
	if fj&255 != 1 {
		goto d
	}
	if base.F64_ne(hu, ht) != 0 {
		goto d
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	jX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = jX
	hx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	hy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.I64_extend_i32_u(fo)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.I64_extend_i32_u(fn) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = hx
	if fo != 1 {
		goto aZ
	}
	if fn&255 != 1 {
		aj = D
		ak = H
		al = K
		am = O
		an = Y
		ao = E
		ap = I
		aq = L
		ar = P
		as = Z
		at = C
		au = F
		av = J
		aw = N
		ax = Q
		ah = c4
		goto b
	}
	if base.F64_eq(hy, hx) != 0 {
		goto n
	}
	aj = D
	ak = H
	al = K
	am = O
	an = Y
	ao = E
	ap = I
	aq = L
	ar = P
	as = Z
	at = C
	au = F
	av = J
	aw = N
	ax = Q
	ah = c4
b:
	lu = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))))
	ne = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ne
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = lv
	zb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(zb))+uint32(_consts[128]))) = uint8(lv)
	aE = b + 4808
	pi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if uint32(pi) < 3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	zc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	pj = dT & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(pj)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, base.I32_trunc_sat_f64_u(zc))
	a = m.M
a0:
	hg = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))))
	aG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hg
	zd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	pk = 7
	*(*uint8)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(zd))+uint32(_consts[139]))) = uint8(pk)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.I64_extend_i32_u(aF) & 255
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	ze = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	cs = dT & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, base.I32_trunc_sat_f64_u(ze))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = fa
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = lw
	zf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = zf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lw
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fa
	Fn2475(m, b+3952, b+1896, b+1880)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	fM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	t5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fM
	zg = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = t5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = zg
	lx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))))
	nf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = lx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fM
	hG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = hG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.I64_extend_i32_u(gd)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))))
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.I64_extend_i32_u(aQ) & 255
	bq = c + 8992
	br = c + 8984
	bs = b + 4456
	bt = b + 4728
	bu = b + 4472
	bv = b + 4744
	if gd == 1 {
		eL = hG
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = t7
	Fn1523(m, b+3936, b+1864)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	zh = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	eL = zh
a1:
	if base.F64_lt(base.F64_abs(eL), float64(9.223372036854776e+18)) == 0 {
		goto a2
	}
	bx = G
	iZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eL))
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 1
	ni = float64(10256)
	if base.F64_ne(hG, base.F64_convert_i32_u(iZ&335544064)) != 0 {
		goto a4
	}
	nj = float64(10262)
a5:
	if gd != 1 {
		goto a6
	}
	fR = nj
a7:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = t9
	Fn3806(m, b+3920, b+1848, 159568, 1320560)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 2
	nk = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nk
	hI = float64(0)
	hJ = base.F64_convert_i32_u(base.B2i32(ly != 1) | base.F64_ne(nk, hI))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = hJ
	if base.F64_gt(hJ, hI)|base.F64_lt(hJ, hI) != 0 {
		bC = B
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ub
	Fn3806(m, b+3904, b+1832, 148856, 1320632)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = lz
	uc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uc
	if lz != 1 {
		goto a9
	}
	i0 = b + 4800
ba:
	eW = *(*float64)(unsafe.Add(a, uint32(i0)))
	if base.F64_lt(base.F64_abs(eW), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	i1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eW))
	i2 = B
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 2
	if i1&base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fR)) != 0 {
		goto bd
	}
	nn = float64(0)
be:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = nn
	bC = i2
a8:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = hh
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uf
	if 1 < uint64(hh+-1) {
		goto bf
	}
	no = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	np = float64(0)
	if base.F64_gt(no, np)|base.F64_lt(no, np) != 1 {
		goto o
	}
bg:
	fd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = eV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fd
	if uint64(eV+-1) <= 1 {
		gh = z
		fe = fd
		hi = eV
		goto P
	}
	if eV != 0 {
		goto bh
	}
	gm = 0
	eg = z
	hN = fd
	hj = 0
Q:
	lD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = lD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = h
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))))
	nv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = nv
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.I64_extend_i32_u(gn)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = uint8(gn)
	if uint32(gn) < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, l1)
	a = m.M
bi:
	lE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = lE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = h
	i7 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2768)) = uint8(i7)
	lF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2760)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = lE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = uint8(i7)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eg
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = uw
	Fn3806(m, b+3840, b+1720, 141608, 1321568)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = uy
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lG
	Fn1316(m, b+3824, l1, b+1704, b+1688)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	py = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(py)
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3240)) = hk
	lI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = lI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = h
	pz = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3264)) = uint8(pz)
	*(*int64)(unsafe.Add(a, uint32(c)+3256)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = lI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hk
	dL = gm
	dO = eg
	c7 = hN
	dr = hj
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = uA
	Fn3806(m, b+3808, b+1672, 141608, 1321640)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 2
	nw = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = nw
	i8 = base.B2i32(lJ == 1) & base.F64_eq(nw, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(i8)
	dP = b + 4440
	if i8 != 1 {
		goto bk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 37
	zi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	pB = 7
	*(*uint8)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(zi))+uint32(_consts[152]))) = uint8(pB)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	zj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, base.I32_trunc_sat_f64_u(zj))
	a = m.M
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c7
	if dL == 0 {
		goto bl
	}
	nx = float64(0)
	if base.F64_gt(c7, nx)|base.F64_lt(c7, nx) != 1 {
		goto p
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = uG
	Fn1279(m, b+4432, l1, b+1624)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = uI
	Fn3806(m, b+3776, b+1608, 147208, 1335752)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ny
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ny
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+992)))
	hO = *(*float64)(unsafe.Add(a, uint32(c)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.I64_extend_i32_u(gp) & 255
	es = c + 992
	et = c + 984
	if 1 < uint32((gp+-1)&255) {
		goto bm
	}
	nz = float64(0)
	if base.F64_gt(hO, nz)|base.F64_lt(hO, nz) != 1 {
		fz = r
		fA = s
		goto i
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	lL = int64(*(*uint8)(unsafe.Add(a, uint32(es))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = lL
	zk = *(*float64)(unsafe.Add(a, uint32(et)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = zk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lL
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = uL
	Fn3806(m, b+3760, b+1576, 176848, 1335824)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = lM
	uM = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = uM
	e0 = b + 4792
	i9 = base.I32_wrap_i64(lM)
	if i9 != 33 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = uO
	Fn1896(m, b+3744, b+1560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uP = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = uQ
	pI = Fn3786(m, b+1544, 26696, 8)
	a = m.M
	hP = base.F64_convert_i32_s(pI)
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = hP
	gq = b + 4776
	if base.F64_eq(hP, float64(0)) != 0 {
		fz = gq
		fA = e0
		goto i
	}
	pJ = 0
	ja = *(*int32)(unsafe.Add(a, _consts[157]))
	jb = ja + 1
	*(*int32)(unsafe.Add(a, _consts[157])) = jb
	pK = *(*int32)(unsafe.Add(a, _consts[158]))
	if ja < pK {
		jf = jb
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	pL = 0
	jc = *(*int32)(unsafe.Add(a, _consts[157]))
	gr = *(*int32)(unsafe.Add(a, _consts[158]))
	if jc <= gr {
		jd = gr
		goto bq
	}
	gs = gr
br:
	if gs != 0 {
		goto bs
	}
	e1 = 8
bt:
	if e1 < jc {
		gs = e1
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = e1
	jd = e1
bq:
	pM = 0
	pN = *(*int32)(unsafe.Add(a, _consts[159]))
	je = Fn1423(m, pN, jd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[159])) = je
	if je != 0 {
		goto bu
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	sd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sd == 0 {
		goto bw
	}
	yX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yY
bx:
	m.G0 = b + 7552
	return
c:
	goto bv
a:
	rD = int32(m.ExcTag)
	yG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if rD == 0 {
		goto by
	}
	m.ExcPending = 1
bz:
	return
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ay
	nS = *(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[160])))
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = nS
	mx = int64(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[161]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = mx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = mx
	nT = *(*float64)(unsafe.Add(a, uint32(af)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = nT
	my = int64(*(*uint8)(unsafe.Add(a, uint32(af)+2800)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = my
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = my
	*(*int64)(unsafe.Add(a, uint32(af)+2792)) = 0
	e4 = aA + base.I32_trunc_sat_f64_u(ay)
	jB = 7
	*(*uint8)(unsafe.Add(a, uint32(e4)+2800)) = uint8(jB)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	zC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	a8 = jA & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	Fn3723(m, base.I32_trunc_sat_f64_u(zC))
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if qY != jB {
		goto bA
	}
	zD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if base.I32_trunc_sat_f64_u(zD) == 0 {
		c3 = g
		goto q
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[160]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ay
	jC = 7
	*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[161]))) = uint8(jC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	zE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	Fn3723(m, base.I32_trunc_sat_f64_u(zE))
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if qZ == jC {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 0
U:
	if aO&255 != 7 {
		goto bC
	}
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		c3 = g
		goto q
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 0
	mz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = mz
	zG = *(*float64)(unsafe.Add(a, uint32(b)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = zG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = mz
	dS = g
bD:
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nW
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mA
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if q5 != 72 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = 1
	zH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	q6 = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(zH))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(q6)
	hU = nW
	hr = mA
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = hr
	if hr != 1 {
		goto V
	}
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if xm != 1 {
		goto V
	}
	zJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if base.F64_lt(hU, zJ) != 0 {
		goto W
	}
	c3 = dS
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ay
	mK = int64(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*int64)(unsafe.Add(a, uint32(az))) = mK
	nZ = *(*float64)(unsafe.Add(a, uint32(aM)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = nZ
	if mK == 1 {
		eM = nZ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = yf
	Fn1523(m, b+2912, b+200)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	zN = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	eM = zN
bG:
	if base.F64_lt(base.F64_abs(eM), float64(9.223372036854776e+18)) == 0 {
		goto bH
	}
	dN = f
	jM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eM))
bI:
	*(*int64)(unsafe.Add(a, uint32(aB))) = 2
	jN = jM & 3
	if jN != 0 {
		goto bJ
	}
	n2 = float64(0)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = n2
	if jN == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	Fn528(m, b+2896, l1)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = yh
	Fn302(m, b+2880, l1, b+184)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = yj
	Fn3806(m, b+2864, b+168, 141608, 1337264)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	hW = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hW
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hs
	*(*int64)(unsafe.Add(a, uint32(aI))) = hs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = hW
	yk = *(*int64)(unsafe.Add(a, uint32(aK)))
	if yk != 1 {
		goto bM
	}
	jO = b + 4720
bN:
	eZ = *(*float64)(unsafe.Add(a, uint32(jO)))
	if base.F64_lt(base.F64_abs(eZ), float64(9.223372036854776e+18)) == 0 {
		goto bO
	}
	dY = e
	jP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eZ))
bP:
	if jP&261930 == 0 {
		gH = d
		goto X
	}
	if hs == 1 {
		eN = hW
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yo
	Fn1523(m, b+2832, b+136)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	zO = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	eN = zO
bQ:
	if base.F64_lt(base.F64_abs(eN), float64(9.223372036854776e+18)) == 0 {
		goto bR
	}
	eF = d
	jQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eN))
bS:
	if jQ&42 == 0 {
		gH = eF
		goto X
	}
	mL = 37
	*(*int64)(unsafe.Add(a, uint32(az))) = mL
	*(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[164]))) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ay
	rt = 2
	*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[165]))) = uint8(rt)
	*(*int64)(unsafe.Add(a, uint32(aB))) = mL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ay
	hZ = *(*float64)(unsafe.Add(a, uint32(af)+3272))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3280)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.I64_extend_i32_u(fF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = hZ
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if mM != 1 {
		goto bT
	}
	if fF != 1 {
		goto g
	}
	if base.F64_ne(n7, hZ) != 0 {
		goto g
	}
Y:
	mN = int64(*(*uint8)(unsafe.Add(a, uint32(af)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = mN
	zP = *(*float64)(unsafe.Add(a, uint32(af)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = zP
	if mN != 1 {
		goto bU
	}
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = yu
bV:
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	rw = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+3216)) = uint8(rw)
	n9 = base.F64_add(n8, float64(1))
	*(*float64)(unsafe.Add(a, uint32(af)+3208)) = n9
	mO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = n8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n9
	e6 = eF
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aC
	if a8 == 0 {
		goto bW
	}
	oa = float64(0)
	if base.F64_gt(aC, oa)|base.F64_lt(aC, oa) != 1 {
		goto r
	}
aa:
	mT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = mT
	fO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fO
	mU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mU
	Fn227(m, b+2752, l1, b+24, b+8)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto c
N:
	if gz != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	dM = e3 & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = v4
	Fn3806(m, b+3416, b+968, 176872, 1336616)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	nP = *(*float64)(unsafe.Add(a, uint32(b)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nP
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 0
	mj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = mj
	zw = *(*float64)(unsafe.Add(a, uint32(b)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = zw
	*(*int64)(unsafe.Add(a, uint32(bE))) = mj
	jx = base.I32_trunc_sat_f64_u(bP)
	fB = bI + jx
	dW = i
bY:
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nQ
	mk = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = mk
	qu = base.B2i32(bD&255 != 72)
	if bD&255 != 72 {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(bH))) = 1
	qv = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(qv)
	hT = nQ
	hp = mk
b0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = hp
	if hp != 1 {
		goto ab
	}
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if wa != 1 {
		goto ab
	}
	zy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if base.F64_lt(hT, zy) != 0 {
		goto ac
	}
b1:
	qQ = 0
	qR = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = qR + -1
	eD = dW
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bJ
	mv = int64(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*int64)(unsafe.Add(a, uint32(bH))) = mv
	zA = *(*float64)(unsafe.Add(a, uint32(bN)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = zA
	if mv != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	qS = e3 & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(qS)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	Fn3694(m, 42, 85048)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1120)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = base.I64_extend_i32_u(gw) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bO
	zq = *(*float64)(unsafe.Add(a, uint32(by)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = zq
	if 1 < uint32((gw+-1)&255) {
		goto b4
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	nO = float64(0)
	if base.F64_gt(nN, nO)|base.F64_lt(nN, nO) == 1 {
		goto ad
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	ew = eh & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	Fn1310(m, b+3512, l1)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if c5&255 != 7 {
		goto b5
	}
	if base.I32_trunc_sat_f64_u(c8) == 0 {
		aR = i
		aS = j
		aT = k
		aU = l
		aV = n
		aW = o
		aX = c9
		aY = da
		aZ = db
		a0 = dc
		a1 = dd
		aI = de
		aD = ds
		aC = dI
		jA = eh
		a2 = df
		a3 = dg
		a4 = dh
		aJ = di
		a5 = c5
		bp = c8
		aK = dj
		aL = dk
		aM = dl
		a6 = dm
		aN = dn
		aO = do
		aP = dJ
		aB = c6
		a9 = dt
		ba = du
		bb = dv
		bc = dw
		bd = dx
		be = dy
		bf = dz
		bg = dA
		bh = dB
		bi = dC
		bj = dD
		bk = dE
		bl = dF
		bm = dG
		bn = dH
		a7 = dp
		az = bR
		af = by
		aA = dq
		ay = bO
		goto T
	}
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	vM = int64(*(*uint8)(unsafe.Add(a, uint32(by)+912)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = vM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bO
	zr = *(*float64)(unsafe.Add(a, uint32(by)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = zr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	ei = by + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	ej = by + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = vO
	Fn3806(m, b+3496, b+1064, 85752, 1336328)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ma
	vP = int64(*(*uint8)(unsafe.Add(a, uint32(by)+1200)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = vP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bO
	zs = *(*float64)(unsafe.Add(a, uint32(by)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = zs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	eA = by + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	eB = by + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = vR
	Fn3806(m, b+3480, b+1048, 96528, 1336400)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = mc
	md = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mc
	me = int64(*(*uint8)(unsafe.Add(a, uint32(by)+1200)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = me
	*(*int64)(unsafe.Add(a, uint32(c6))) = md
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bO
	zt = *(*float64)(unsafe.Add(a, uint32(by)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = zt
	vS = int64(*(*uint8)(unsafe.Add(a, uint32(by)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = vS
	zu = *(*float64)(unsafe.Add(a, uint32(by)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = zu
	eP = b + 4792
	if me != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	Fn3694(m, 42, 85048)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	goto f
i:
	c9 = p
	da = fz
	db = fA
	dc = es
	dd = et
	de = dP
	ds = dr
	dI = c7
	eh = dL
	df = bC
	dg = dO
	dh = bx
	di = bs
	c5 = aQ
	c8 = bo
	dj = bt
	dk = bq
	dl = br
	dm = bu
	dn = bv
	do = aF
	dJ = aG
	c6 = aE
	dt = aj
	du = ak
	dv = al
	dw = am
	dx = an
	dy = ao
	dz = ap
	dA = aq
	dB = ar
	dC = as
	dD = at
	dE = au
	dF = av
	dG = aw
	dH = ax
	dp = ah
	bR = t
	by = c
	dq = q
	bO = h
	goto h
M:
	if ji != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	dR = eu & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = uS
	Fn3806(m, b+3728, b+1416, 91560, 1335896)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	uT = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uU
	pR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if pR != 9 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = uW
	Fn1996(m, b+3712, b+1384)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uY
b9:
	u3 = *(*int64)(unsafe.Add(a, uint32(bF)))
	if u3 != 1 {
		goto ca
	}
	jj = b + 4800
cb:
	eY = *(*float64)(unsafe.Add(a, uint32(jj)))
	if base.F64_lt(base.F64_abs(eY), float64(9.223372036854776e+18)) == 0 {
		goto cc
	}
	ev = p
	jk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eY))
cd:
	nD = base.F64_convert_i32_u(int32(uint32(jk)>>7) & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = nD
	lN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = lN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = lN
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = u7
	*(*int64)(unsafe.Add(a, uint32(bz))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bw
	hR = *(*float64)(unsafe.Add(a, uint32(ai)+1128))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = base.I64_extend_i32_u(fx)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = hR
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if lO != 1 {
		goto ce
	}
	if fx != 1 {
		goto j
	}
	if base.F64_eq(nE, hR) != 0 {
		goto t
	}
j:
	*(*int64)(unsafe.Add(a, uint32(bF))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bw
	hS = *(*float64)(unsafe.Add(a, uint32(ai)+1144))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.I64_extend_i32_u(fy)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = hS
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if lP != 1 {
		goto cf
	}
	if fy != 1 {
		goto k
	}
	if base.F64_eq(nF, hS) != 0 {
		goto u
	}
k:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	zl = *(*float64)(unsafe.Add(a, uint32(ai)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+3656)) = zl
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lQ
	pX = Fn3804(m, b+1288, b+1272)
	a = m.M
	if pX != 0 {
		goto cg
	}
	lR = 37
	*(*int64)(unsafe.Add(a, uint32(ct))) = lR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	zm = *(*float64)(unsafe.Add(a, uint32(ai)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = zm
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+1184)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lS
	pY = Fn3804(m, b+1256, b+1240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bz))) = lR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bw
	if pY == 0 {
		goto ch
	}
	nG = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[176])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = nG
	lT = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[177]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = lT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lT
l:
	*(*int64)(unsafe.Add(a, uint32(bz))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bw
	vw = int64(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*int64)(unsafe.Add(a, uint32(bF))) = vw
	zo = *(*float64)(unsafe.Add(a, uint32(cv)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = zo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = vy
	Fn3806(m, b+3624, b+1224, 176848, 1336040)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = bw
	l6 = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l6
	zp = *(*float64)(unsafe.Add(a, uint32(ai)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = zp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ho
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = vB
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = l6
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = vH
	Fn2507(m, b+3608, b+1208, b+1192, b+1176, b+1160, b+1144, b+1128)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	p9 = 0
	qa = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = qa + -1
	c9 = ev
	da = ct
	db = bQ
	dc = cu
	dd = cv
	de = cw
	ds = cK
	dI = c0
	eh = eu
	df = cx
	dg = cy
	dh = cz
	di = cA
	c5 = cB
	c8 = c1
	dj = cC
	dk = cD
	dl = cE
	dm = cF
	dn = cG
	do = cH
	dJ = c2
	c6 = bF
	dt = cL
	du = cM
	dv = cN
	dw = cO
	dx = cP
	dy = cQ
	dz = cR
	dA = cS
	dB = cT
	dC = cU
	dD = cV
	dE = cW
	dF = cX
	dG = cY
	dH = cZ
	dp = cI
	bR = bz
	by = ai
	dq = cJ
	bO = bw
	goto h
d:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h
	jW = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = jW
	hv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	hw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = base.I64_extend_i32_u(fm)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = base.I64_extend_i32_u(fl) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = hv
	if fm != 1 {
		goto ci
	}
	if fl&255 != 1 {
		goto c
	}
	if base.F64_eq(hw, hv) != 0 {
		goto e
	}
	goto c
aY:
	if fk&127 != 67 {
		goto cj
	}
	if fj&127 == 67 {
		goto ck
	}
cj:
	if fk != fj&255 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(hu) != base.I32_trunc_sat_f64_u(ht) {
		goto d
	}
	goto e
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	of = dT & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(of)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = sh
	og = Fn3787(m, b+2728, b+2712)
	a = m.M
	if og != 0 {
		goto e
	}
	goto d
ci:
	if fm&127 != 67 {
		goto cl
	}
	if fl&127 == 67 {
		goto cm
	}
cl:
	if fm != fl&255 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(hw) == base.I32_trunc_sat_f64_u(hv) {
		goto e
	}
	goto c
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	oh = dT & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(oh)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = sl
	oi = Fn3787(m, b+2696, b+2680)
	a = m.M
	if oi == 0 {
		goto c
	}
	goto e
n:
	gK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gK
	bA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = h
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = fG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bA
	fH = base.I64_extend_i32_u(fp)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = fH
	jY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	yZ = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = jY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	ag = dT & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jY
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fG
	Fn2475(m, b+4752, b+2632, b+2616)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	y0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	y1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(y0))+uint32(_consts[185]))) = y1
	y2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(y2))+uint32(_consts[184]))) = uint8(jZ)
	if uint32(base.I32_wrap_i64(jZ)) < 3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	y3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, base.I32_trunc_sat_f64_u(y3))
	a = m.M
cn:
	gL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))))
	bB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gL
	fI = base.I64_extend_i32_u(fq)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = fI
	hz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))))
	hA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.I64_extend_i32_u(fs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = base.I64_extend_i32_u(fr) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = hz
	if fs != 1 {
		goto co
	}
	ae = c4
	dU = base.B2i32(fr&255 == 1) & base.F64_eq(hA, hz)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_s(dU)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	hB = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = base.I64_extend_i32_u(fT) & 255
	if 1 < uint32((fT+-1)&255) {
		goto cp
	}
	mW = float64(0)
	fU = base.F64_gt(hB, mW) | base.F64_lt(hB, mW) ^ 1
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 2
	hC = base.F64_convert_i32_u(fU)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hC
	mX = float64(0)
	if base.F64_gt(hC, mX)|base.F64_lt(hC, mX) != 0 {
		goto cq
	}
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if sx != 1 {
		goto af
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if sy != 1 {
		goto af
	}
	y4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	y5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	h2 = base.F64_le(y4, y5)
cr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = base.F64_convert_i32_u(h2)
cq:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = gM
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = sD
	if 1 < uint64(gM+-1) {
		goto cs
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	mZ = float64(0)
	if base.F64_gt(mY, mZ)|base.F64_lt(mY, mZ) != 1 {
		goto w
	}
	dZ = D
	d0 = H
	d1 = K
	d2 = O
	d3 = Y
	d4 = E
	d5 = I
	d6 = L
	d7 = P
	d8 = Z
	d9 = C
	ea = F
	eb = J
	ec = N
	ed = Q
x:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = h
	ls = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ls
	fb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))))
	fc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = base.I64_extend_i32_u(fw)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = base.I64_extend_i32_u(fv) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = fb
	if fw != 1 {
		goto ct
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	iX = base.B2i32(fv&255 != 1) | base.F64_ne(fc, fb)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_convert_i32_u(iX)
	if iX != 0 {
		goto m
	}
	aj = dZ
	ak = d0
	al = d1
	am = d2
	an = d3
	ao = d4
	ap = d5
	aq = d6
	ar = d7
	as = d8
	at = d9
	au = ea
	av = eb
	aw = ec
	ax = ed
	ah = ae
	goto b
aZ:
	if fo&127 != 67 {
		goto cu
	}
	if fn&127 == 67 {
		goto cv
	}
cu:
	if fo != fn&255 {
		aj = D
		ak = H
		al = K
		am = O
		an = Y
		ao = E
		ap = I
		aq = L
		ar = P
		as = Z
		at = C
		au = F
		av = J
		aw = N
		ax = Q
		ah = c4
		goto b
	}
	if base.I32_trunc_sat_f64_u(hy) == base.I32_trunc_sat_f64_u(hx) {
		goto n
	}
	aj = D
	ak = H
	al = K
	am = O
	an = Y
	ao = E
	ap = I
	aq = L
	ar = P
	as = Z
	at = C
	au = F
	av = J
	aw = N
	ax = Q
	ah = c4
	goto b
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	oj = dT & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(oj)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = sp
	ok = Fn3787(m, b+2664, b+2648)
	a = m.M
	if ok == 0 {
		aj = D
		ak = H
		al = K
		am = O
		an = Y
		ao = E
		ap = I
		aq = L
		ar = P
		as = Z
		at = C
		au = F
		av = J
		aw = N
		ax = Q
		ah = c4
		goto b
	}
	goto n
co:
	if fs&127 != 67 {
		goto cw
	}
	if fr&127 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c4
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
		sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
		*(*int64)(unsafe.Add(a, uint32(b)+2608)) = sr
		ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
		*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ss
		st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
		*(*int64)(unsafe.Add(a, uint32(b)+2584)) = st
		su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
		*(*int64)(unsafe.Add(a, uint32(b)+2592)) = su
		h1 = Fn3787(m, b+2600, b+2584)
		a = m.M
		ae = h1
		dU = h1
		goto v
	}
cw:
	if fs != fr&255 {
		ae = c4
		dU = 0
		goto v
	}
	ae = c4
	dU = base.B2i32(base.I32_trunc_sat_f64_u(hA) == base.I32_trunc_sat_f64_u(hz))
	goto v
cp:
	if fT&255 == 0 {
		fU = 1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = sw
	om = Fn3680(m, b+2568)
	a = m.M
	fU = base.B2i32(om == 0)
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = sC
	on = Fn3800(m, b+2552, b+2536)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	h2 = base.B2i32(on < 1)
	goto cr
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = h
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	hD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = base.I64_extend_i32_u(fV) & 255
	if 1 < uint32((fV+-1)&255) {
		goto cx
	}
	m0 = float64(0)
	if base.F64_gt(hD, m0)|base.F64_lt(hD, m0) == 1 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tP = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = tP
	tQ = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = tQ
	Fn3806(m, b+4688, b+2008, 84560, 1320416)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = k0
	Fn3806(m, b+4064, b+1992, 135360, 1320488)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	if dU != 0 {
		goto cy
	}
	na = float64(176128)
cz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = na
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k2
	ha = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ha
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = h
	k3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k3
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = tR
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = k3
	eq = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = k1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	ef = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = ef
	k4 = base.I64_extend_i32_u(iH)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = ha
	if dU != 0 {
		goto cA
	}
	hF = float64(159056)
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = hF
	k5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = k5
	er = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	k7 = k6 + -1
	if 3 < uint64(k7) {
		goto y
	}
	switch base.I32_wrap_i64(k7) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cC
	}
	k8 = base.I64_reinterpret_f64(er)
	if 18444492273895866367 < uint64(k8) {
		goto cD
	}
	k9 = k8
cE:
	ez = Y
	hb = k9
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = hb
	switch fp + -1 {
	case 0:
		goto cF
	default:
	case 3:
		goto cG
	}
cH:
	eI = O
	hc = fH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bA)) | -2251799813685248
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = hc
	switch fq + -1 {
	case 0:
		goto cI
	default:
	case 3:
		goto cJ
	}
cK:
	eU = K
	hd = fI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bB)) | -2251799813685248
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = hd
	switch iG + -1 {
	case 0:
		goto cL
	default:
	case 3:
		goto cM
	}
cN:
	e9 = H
	he = base.I64_extend_i32_u(iG)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(eq)) | -2251799813685248
al:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = he
	switch iH + -1 {
	case 0:
		goto cO
	default:
	case 3:
		goto cP
	}
cQ:
	fL = D
	hf = k4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ef)) | -2251799813685248
am:
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(hF)) | -536561674354688
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = tX
	Fn2513(m, b+4048, b+1976, b+1960, b+1944, 6, b+3984)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = tZ
	dZ = fL
	d0 = e9
	d1 = eU
	d2 = eI
	d3 = ez
	d4 = E
	d5 = I
	d6 = L
	d7 = P
	d8 = Z
	d9 = C
	ea = F
	eb = J
	ec = N
	ed = Q
	goto x
cs:
	if gM == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = sF
	op = Fn3680(m, b+2520)
	a = m.M
	if op != 0 {
		dZ = D
		d0 = H
		d1 = K
		d2 = O
		d3 = Y
		d4 = E
		d5 = I
		d6 = L
		d7 = P
		d8 = Z
		d9 = C
		ea = F
		eb = J
		ec = N
		ed = Q
		goto x
	}
	goto w
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = h
	j0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j0
	y6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = y6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = j0
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = sI
	Fn3806(m, b+4656, b+2488, 145608, 1319984)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = sK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sL = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = sM
	Fn3806(m, b+4624, b+2472, 84560, 1320056)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = sO
	Fn3806(m, b+4608, b+2456, 135360, 1320128)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if ou != 6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = sQ
	Fn1927(m, b+4272, b+2328)
	a = m.M
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	if 1 < uint64(j1+-1) {
		goto cS
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	m2 = float64(0)
	if base.F64_gt(m1, m2)|base.F64_lt(m1, m2) == 1 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tk = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = tk
	tl = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = tl
	Fn3806(m, b+4576, b+2216, 84560, 1320344)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if dU != 0 {
		goto cT
	}
	m7 = float64(176128)
cU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = m7
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = tn
	gZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = gZ
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = to
	tp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = tp
	y8 = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = y8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = gZ
	tq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	y9 = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = gZ
	if dU != 0 {
		goto cV
	}
	m8 = float64(159056)
cW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	iC = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	iD = 72
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(iC<<1)+uint32(_consts[210]))))
	f6 = iC * 12
	ft = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[211])))
	oZ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[212])))
	if uint32(oZ) <= uint32(ft) {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[211]))) = ft + iE
	o0 = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*uint8)(unsafe.Add(a, uint32(o0+int32(uint32(ft)>>4)))) = uint8(iD)
	dV = ft
cY:
	fu = q + dV
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = dV + 16
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = iF
	*(*int64)(unsafe.Add(a, uint32(fu)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ts
	Fn3768(m, dV, iF, b+2200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = tu
	Fn3768(m, dV, 1, b+2184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = tw
	Fn3768(m, dV, 2, b+2168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ty
	Fn3768(m, dV, 3, b+2152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = tA
	Fn3768(m, dV, 4, b+2136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = tC
	Fn3768(m, dV, 5, b+2120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu))) = 6
	kS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = kS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = base.F64_convert_i32_u(dV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kS
	Fn1776(m, b+4168, b+2104, b+2088, b+2072)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	za = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	kT = C
	kU = F
	kV = J
	kW = N
	kX = Q
	m9 = za
	kY = tI
cZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = kY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = m9
	g0 = E
	g1 = I
	g2 = L
	g3 = P
	g4 = Z
	g5 = kT
	g6 = kU
	g7 = kV
	g8 = kW
	g9 = kX
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = tO
	Fn2464(m, b+4704, b+2056, b+2040, b+2024)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	dZ = D
	d0 = H
	d1 = K
	d2 = O
	d3 = Y
	d4 = g0
	d5 = g1
	d6 = g2
	d7 = g3
	d8 = g4
	d9 = g5
	ea = g6
	eb = g7
	ec = g8
	ed = g9
	goto x
cx:
	if fV&255 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = sH
	oq = Fn3680(m, b+2504)
	a = m.M
	if oq == 0 {
		goto ah
	}
	goto ag
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = s5
	Fn3806(m, b+4512, b+2440, 86128, 1685312)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	s6 = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = s6
	s7 = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = s7
	Fn3806(m, b+4496, b+2424, 84560, 1685384)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = s9
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if 1 < uint64(kt+-1) {
		goto c1
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	m4 = float64(0)
	if base.F64_gt(m3, m4)|base.F64_lt(m3, m4) != 1 {
		goto z
	}
	gS = -536561674178592
ap:
	en = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	eo = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if 1 < uint64(ku+-1) {
		goto c2
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	m6 = float64(0)
	if base.F64_gt(m5, m6)|base.F64_lt(m5, m6) != 1 {
		goto A
	}
	gT = -536561674270112
aq:
	kv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = kv
	ep = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	kx = kw + -1
	if 3 < uint64(kx) {
		goto B
	}
	switch base.I32_wrap_i64(kx) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto c3
	}
	ky = base.I64_reinterpret_f64(ep)
	if 18444492273895866367 < uint64(ky) {
		goto c4
	}
	kz = ky
c5:
	ey = Z
	gU = kz
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = gU
	switch fp + -1 {
	case 0:
		goto c6
	default:
	case 3:
		goto c7
	}
c8:
	eH = P
	gV = fH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bA)) | -2251799813685248
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = gV
	switch fq + -1 {
	case 0:
		goto c9
	default:
	case 3:
		goto da
	}
db:
	eT = L
	gW = fI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bB)) | -2251799813685248
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = gW
	switch im + -1 {
	case 0:
		goto dc
	default:
	case 3:
		goto dd
	}
de:
	e8 = I
	gX = base.I64_extend_i32_u(im)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(eo)) | -2251799813685248
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = gX
	switch il + -1 {
	case 0:
		goto df
	default:
	case 3:
		goto dg
	}
dh:
	fK = E
	gY = base.I64_extend_i32_u(il)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(en)) | -2251799813685248
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = tj
	Fn2513(m, b+4592, b+2376, b+2360, b+2344, 7, b+4080)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	g0 = fK
	g1 = e8
	g2 = eT
	g3 = eH
	g4 = ey
	g5 = C
	g6 = F
	g7 = J
	g8 = N
	g9 = Q
	goto c0
an:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = j3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j3
	Fn3806(m, b+4560, b+2296, 86128, 1320200)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = sU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sV = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = sV
	sW = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = sW
	Fn3806(m, b+4528, b+2280, 84560, 1320272)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = h
	if dU != 0 {
		goto di
	}
	hE = float64(176128)
dj:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 195
	ee = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ee
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	j4 = base.I64_extend_i32_u(h3)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j4
	j5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = j5
	el = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	em = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	j7 = j6 + -1
	if 3 < uint64(j7) {
		goto C
	}
	switch base.I32_wrap_i64(j7) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto dk
	}
	j8 = base.I64_reinterpret_f64(em)
	if 18444492273895866367 < uint64(j8) {
		goto dl
	}
	j9 = j8
dm:
	ex = Q
	gN = j9
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(hE)) | -536561674354688
	switch fp + -1 {
	case 0:
		goto dn
	default:
	case 3:
		goto do
	}
dp:
	eG = N
	gO = fH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bA)) | -2251799813685248
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = gO
	switch fq + -1 {
	case 0:
		goto dq
	default:
	case 3:
		goto dr
	}
ds:
	eS = J
	gP = fI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bB)) | -2251799813685248
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = gP
	switch h3 + -1 {
	case 0:
		goto dt
	default:
	case 3:
		goto du
	}
dv:
	e7 = F
	gQ = j4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ee)) | -2251799813685248
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = gQ
	switch h4 + -1 {
	case 0:
		goto dw
	default:
	case 3:
		goto dx
	}
dy:
	fJ = C
	gR = base.I64_extend_i32_u(h4)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(el)) | -2251799813685248
aA:
	if dU != 0 {
		goto dz
	}
	ks = -536561674195632
dA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = s2
	Fn2513(m, b+4256, b+2264, b+2248, b+2232, 7, b+4184)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	y7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	kT = fJ
	kU = e7
	kV = eS
	kW = eG
	kX = ex
	m9 = y7
	kY = s3
	goto cZ
cS:
	if j1 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = sS
	ov = Fn3680(m, b+2312)
	a = m.M
	if ov == 0 {
		goto ao
	}
	goto an
di:
	hE = float64(176096)
	goto dj
C:
	ex = Q
	gN = j6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(em)) | -2251799813685248
	goto aw
dk:
	if base.F64_ge(em, float64(0)) == 0 {
		goto dB
	}
	if base.F64_lt(em, float64(4.294967296e+09)) != 0 {
		goto C
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(em, float64(2.251799813685248e+15)) == 0 {
		goto aB
	}
	if base.F64_lt(em, float64(2.251804108652544e+15)) == 0 {
		goto aB
	}
	h7 = base.I32_trunc_sat_f64_u(base.F64_add(em, float64(-2.251799813685248e+15)))
dC:
	kb = base.I64_extend_i32_u(h7) | -2212217395085312
	ex = kb
	gN = kb
	goto aw
dl:
	j9 = 9221120237041090560
	goto dm
aB:
	oy = 0
	h5 = Fn3674(m, oy, 4)
	a = m.M
	oz = *(*int32)(unsafe.Add(a, _consts[124]))
	fW = h5 + oz
	ka = base.I64_trunc_sat_f64_u(base.F64_abs(em))
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = ka
	*(*int32)(unsafe.Add(a, uint32(fW))) = base.F64_lt(em, float64(0))
	if uint64(ka) < 4294967296 {
		goto dD
	}
	h6 = 2
dE:
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = h6
	h7 = h5
	goto dC
dD:
	h6 = 1
	goto dE
do:
	if base.F64_ge(bA, float64(0)) == 0 {
		goto dF
	}
	if base.F64_lt(bA, float64(4.294967296e+09)) != 0 {
		goto dp
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(bA, float64(2.251799813685248e+15)) == 0 {
		goto aC
	}
	if base.F64_lt(bA, float64(2.251804108652544e+15)) == 0 {
		goto aC
	}
	ia = base.I32_trunc_sat_f64_u(base.F64_add(bA, float64(-2.251799813685248e+15)))
dG:
	kf = base.I64_extend_i32_u(ia) | -2212217395085312
	eG = kf
	gO = kf
	goto ax
dn:
	kc = base.I64_reinterpret_f64(bA)
	if 18444492273895866367 < uint64(kc) {
		goto dH
	}
	kd = kc
dI:
	eG = N
	gO = kd
	goto ax
dH:
	kd = 9221120237041090560
	goto dI
aC:
	oA = 0
	h8 = Fn3674(m, oA, 4)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, _consts[124]))
	fX = h8 + oB
	ke = base.I64_trunc_sat_f64_u(base.F64_abs(bA))
	*(*int64)(unsafe.Add(a, uint32(fX)+8)) = ke
	*(*int32)(unsafe.Add(a, uint32(fX))) = base.F64_lt(bA, float64(0))
	if uint64(ke) < 4294967296 {
		goto dJ
	}
	h9 = 2
dK:
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = h9
	ia = h8
	goto dG
dJ:
	h9 = 1
	goto dK
dr:
	if base.F64_ge(bB, float64(0)) == 0 {
		goto dL
	}
	if base.F64_lt(bB, float64(4.294967296e+09)) != 0 {
		goto ds
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(bB, float64(2.251799813685248e+15)) == 0 {
		goto aD
	}
	if base.F64_lt(bB, float64(2.251804108652544e+15)) == 0 {
		goto aD
	}
	id = base.I32_trunc_sat_f64_u(base.F64_add(bB, float64(-2.251799813685248e+15)))
dM:
	kj = base.I64_extend_i32_u(id) | -2212217395085312
	eS = kj
	gP = kj
	goto ay
dq:
	kg = base.I64_reinterpret_f64(bB)
	if 18444492273895866367 < uint64(kg) {
		goto dN
	}
	kh = kg
dO:
	eS = J
	gP = kh
	goto ay
dN:
	kh = 9221120237041090560
	goto dO
aD:
	oC = 0
	ib = Fn3674(m, oC, 4)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, _consts[124]))
	fY = ib + oD
	ki = base.I64_trunc_sat_f64_u(base.F64_abs(bB))
	*(*int64)(unsafe.Add(a, uint32(fY)+8)) = ki
	*(*int32)(unsafe.Add(a, uint32(fY))) = base.F64_lt(bB, float64(0))
	if uint64(ki) < 4294967296 {
		goto dP
	}
	ic = 2
dQ:
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = ic
	id = ib
	goto dM
dP:
	ic = 1
	goto dQ
du:
	if base.F64_ge(ee, float64(0)) == 0 {
		goto dR
	}
	if base.F64_lt(ee, float64(4.294967296e+09)) != 0 {
		goto dv
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(ee, float64(2.251799813685248e+15)) == 0 {
		goto aE
	}
	if base.F64_lt(ee, float64(2.251804108652544e+15)) == 0 {
		goto aE
	}
	ih = base.I32_trunc_sat_f64_u(base.F64_add(ee, float64(-2.251799813685248e+15)))
dS:
	kn = base.I64_extend_i32_u(ih) | -2212217395085312
	e7 = kn
	gQ = kn
	goto az
dt:
	kk = base.I64_reinterpret_f64(ee)
	if 18444492273895866367 < uint64(kk) {
		goto dT
	}
	kl = kk
dU:
	e7 = F
	gQ = kl
	goto az
dT:
	kl = 9221120237041090560
	goto dU
aE:
	oE = 0
	ie = Fn3674(m, oE, 4)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, _consts[124]))
	fZ = ie + oF
	km = base.I64_trunc_sat_f64_u(base.F64_abs(ee))
	*(*int64)(unsafe.Add(a, uint32(fZ)+8)) = km
	*(*int32)(unsafe.Add(a, uint32(fZ))) = base.F64_lt(ee, float64(0))
	if uint64(km) < 4294967296 {
		goto dV
	}
	ig = 2
dW:
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = ig
	ih = ie
	goto dS
dV:
	ig = 1
	goto dW
dx:
	if base.F64_ge(el, float64(0)) == 0 {
		goto dX
	}
	if base.F64_lt(el, float64(4.294967296e+09)) != 0 {
		goto dy
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(el, float64(2.251799813685248e+15)) == 0 {
		goto aF
	}
	if base.F64_lt(el, float64(2.251804108652544e+15)) == 0 {
		goto aF
	}
	ik = base.I32_trunc_sat_f64_u(base.F64_add(el, float64(-2.251799813685248e+15)))
dY:
	kr = base.I64_extend_i32_u(ik) | -2212217395085312
	fJ = kr
	gR = kr
	goto aA
dw:
	ko = base.I64_reinterpret_f64(el)
	if 18444492273895866367 < uint64(ko) {
		goto dZ
	}
	kp = ko
d0:
	fJ = C
	gR = kp
	goto aA
dZ:
	kp = 9221120237041090560
	goto d0
aF:
	oG = 0
	ii = Fn3674(m, oG, 4)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, _consts[124]))
	f0 = ii + oH
	kq = base.I64_trunc_sat_f64_u(base.F64_abs(el))
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = kq
	*(*int32)(unsafe.Add(a, uint32(f0))) = base.F64_lt(el, float64(0))
	if uint64(kq) < 4294967296 {
		goto d1
	}
	ij = 2
d2:
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = ij
	ik = ii
	goto dY
d1:
	ij = 1
	goto d2
dz:
	ks = -536561674270112
	goto dA
z:
	gS = -536561674178560
	goto ap
c1:
	if kt == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = tb
	oL = Fn3680(m, b+2408)
	a = m.M
	if oL == 0 {
		goto z
	}
	gS = -536561674178592
	goto ap
A:
	gT = -536561674195632
	goto aq
c2:
	if ku == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = td
	oM = Fn3680(m, b+2392)
	a = m.M
	if oM == 0 {
		goto A
	}
	gT = -536561674270112
	goto aq
B:
	ey = Z
	gU = kw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ep)) | -2251799813685248
	goto ar
c3:
	if base.F64_ge(ep, float64(0)) == 0 {
		goto d3
	}
	if base.F64_lt(ep, float64(4.294967296e+09)) != 0 {
		goto B
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(ep, float64(2.251799813685248e+15)) == 0 {
		goto aG
	}
	if base.F64_lt(ep, float64(2.251804108652544e+15)) == 0 {
		goto aG
	}
	ip = base.I32_trunc_sat_f64_u(base.F64_add(ep, float64(-2.251799813685248e+15)))
d4:
	kB = base.I64_extend_i32_u(ip) | -2212217395085312
	ey = kB
	gU = kB
	goto ar
c4:
	kz = 9221120237041090560
	goto c5
aG:
	oN = 0
	in = Fn3674(m, oN, 4)
	a = m.M
	oO = *(*int32)(unsafe.Add(a, _consts[124]))
	f1 = in + oO
	kA = base.I64_trunc_sat_f64_u(base.F64_abs(ep))
	*(*int64)(unsafe.Add(a, uint32(f1)+8)) = kA
	*(*int32)(unsafe.Add(a, uint32(f1))) = base.F64_lt(ep, float64(0))
	if uint64(kA) < 4294967296 {
		goto d5
	}
	io = 2
d6:
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = io
	ip = in
	goto d4
d5:
	io = 1
	goto d6
c7:
	if base.F64_ge(bA, float64(0)) == 0 {
		goto d7
	}
	if base.F64_lt(bA, float64(4.294967296e+09)) != 0 {
		goto c8
	}
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(bA, float64(2.251799813685248e+15)) == 0 {
		goto aH
	}
	if base.F64_lt(bA, float64(2.251804108652544e+15)) == 0 {
		goto aH
	}
	is = base.I32_trunc_sat_f64_u(base.F64_add(bA, float64(-2.251799813685248e+15)))
d8:
	kF = base.I64_extend_i32_u(is) | -2212217395085312
	eH = kF
	gV = kF
	goto as
c6:
	kC = base.I64_reinterpret_f64(bA)
	if 18444492273895866367 < uint64(kC) {
		goto d9
	}
	kD = kC
ea:
	eH = P
	gV = kD
	goto as
d9:
	kD = 9221120237041090560
	goto ea
aH:
	oP = 0
	iq = Fn3674(m, oP, 4)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, _consts[124]))
	f2 = iq + oQ
	kE = base.I64_trunc_sat_f64_u(base.F64_abs(bA))
	*(*int64)(unsafe.Add(a, uint32(f2)+8)) = kE
	*(*int32)(unsafe.Add(a, uint32(f2))) = base.F64_lt(bA, float64(0))
	if uint64(kE) < 4294967296 {
		goto eb
	}
	ir = 2
ec:
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = ir
	is = iq
	goto d8
eb:
	ir = 1
	goto ec
da:
	if base.F64_ge(bB, float64(0)) == 0 {
		goto ed
	}
	if base.F64_lt(bB, float64(4.294967296e+09)) != 0 {
		goto db
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(bB, float64(2.251799813685248e+15)) == 0 {
		goto aI
	}
	if base.F64_lt(bB, float64(2.251804108652544e+15)) == 0 {
		goto aI
	}
	iv = base.I32_trunc_sat_f64_u(base.F64_add(bB, float64(-2.251799813685248e+15)))
ee:
	kJ = base.I64_extend_i32_u(iv) | -2212217395085312
	eT = kJ
	gW = kJ
	goto at
c9:
	kG = base.I64_reinterpret_f64(bB)
	if 18444492273895866367 < uint64(kG) {
		goto ef
	}
	kH = kG
eg:
	eT = L
	gW = kH
	goto at
ef:
	kH = 9221120237041090560
	goto eg
aI:
	oR = 0
	it = Fn3674(m, oR, 4)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, _consts[124]))
	f3 = it + oS
	kI = base.I64_trunc_sat_f64_u(base.F64_abs(bB))
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = kI
	*(*int32)(unsafe.Add(a, uint32(f3))) = base.F64_lt(bB, float64(0))
	if uint64(kI) < 4294967296 {
		goto eh
	}
	iu = 2
ei:
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = iu
	iv = it
	goto ee
eh:
	iu = 1
	goto ei
dd:
	if base.F64_ge(eo, float64(0)) == 0 {
		goto ej
	}
	if base.F64_lt(eo, float64(4.294967296e+09)) != 0 {
		goto de
	}
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(eo, float64(2.251799813685248e+15)) == 0 {
		goto aJ
	}
	if base.F64_lt(eo, float64(2.251804108652544e+15)) == 0 {
		goto aJ
	}
	iy = base.I32_trunc_sat_f64_u(base.F64_add(eo, float64(-2.251799813685248e+15)))
ek:
	kN = base.I64_extend_i32_u(iy) | -2212217395085312
	e8 = kN
	gX = kN
	goto au
dc:
	kK = base.I64_reinterpret_f64(eo)
	if 18444492273895866367 < uint64(kK) {
		goto el
	}
	kL = kK
em:
	e8 = I
	gX = kL
	goto au
el:
	kL = 9221120237041090560
	goto em
aJ:
	oT = 0
	iw = Fn3674(m, oT, 4)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, _consts[124]))
	f4 = iw + oU
	kM = base.I64_trunc_sat_f64_u(base.F64_abs(eo))
	*(*int64)(unsafe.Add(a, uint32(f4)+8)) = kM
	*(*int32)(unsafe.Add(a, uint32(f4))) = base.F64_lt(eo, float64(0))
	if uint64(kM) < 4294967296 {
		goto en
	}
	ix = 2
eo:
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = ix
	iy = iw
	goto ek
en:
	ix = 1
	goto eo
dg:
	if base.F64_ge(en, float64(0)) == 0 {
		goto ep
	}
	if base.F64_lt(en, float64(4.294967296e+09)) != 0 {
		goto dh
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(en, float64(2.251799813685248e+15)) == 0 {
		goto aK
	}
	if base.F64_lt(en, float64(2.251804108652544e+15)) == 0 {
		goto aK
	}
	iB = base.I32_trunc_sat_f64_u(base.F64_add(en, float64(-2.251799813685248e+15)))
eq:
	kR = base.I64_extend_i32_u(iB) | -2212217395085312
	fK = kR
	gY = kR
	goto av
df:
	kO = base.I64_reinterpret_f64(en)
	if 18444492273895866367 < uint64(kO) {
		goto er
	}
	kP = kO
es:
	fK = E
	gY = kP
	goto av
er:
	kP = 9221120237041090560
	goto es
aK:
	oV = 0
	iz = Fn3674(m, oV, 4)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, _consts[124]))
	f5 = iz + oW
	kQ = base.I64_trunc_sat_f64_u(base.F64_abs(en))
	*(*int64)(unsafe.Add(a, uint32(f5)+8)) = kQ
	*(*int32)(unsafe.Add(a, uint32(f5))) = base.F64_lt(en, float64(0))
	if uint64(kQ) < 4294967296 {
		goto et
	}
	iA = 2
eu:
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = iA
	iB = iz
	goto eq
et:
	iA = 1
	goto eu
cT:
	m7 = float64(176096)
	goto cU
cV:
	m8 = float64(84576)
	goto cW
cX:
	o1 = Fn3696(m, iE, iD)
	a = m.M
	dV = o1
	goto cY
cy:
	na = float64(176096)
	goto cz
cA:
	hF = float64(176152)
	goto cB
y:
	ez = Y
	hb = k6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(er)) | -2251799813685248
	goto ai
cC:
	if base.F64_ge(er, float64(0)) == 0 {
		goto ev
	}
	if base.F64_lt(er, float64(4.294967296e+09)) != 0 {
		goto y
	}
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(er, float64(2.251799813685248e+15)) == 0 {
		goto aL
	}
	if base.F64_lt(er, float64(2.251804108652544e+15)) == 0 {
		goto aL
	}
	iK = base.I32_trunc_sat_f64_u(base.F64_add(er, float64(-2.251799813685248e+15)))
ew:
	lb = base.I64_extend_i32_u(iK) | -2212217395085312
	ez = lb
	hb = lb
	goto ai
cD:
	k9 = 9221120237041090560
	goto cE
aL:
	o6 = 0
	iI = Fn3674(m, o6, 4)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, _consts[124]))
	f7 = iI + o7
	la = base.I64_trunc_sat_f64_u(base.F64_abs(er))
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = la
	*(*int32)(unsafe.Add(a, uint32(f7))) = base.F64_lt(er, float64(0))
	if uint64(la) < 4294967296 {
		goto ex
	}
	iJ = 2
ey:
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = iJ
	iK = iI
	goto ew
ex:
	iJ = 1
	goto ey
cG:
	if base.F64_ge(bA, float64(0)) == 0 {
		goto ez
	}
	if base.F64_lt(bA, float64(4.294967296e+09)) != 0 {
		goto cH
	}
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(bA, float64(2.251799813685248e+15)) == 0 {
		goto aM
	}
	if base.F64_lt(bA, float64(2.251804108652544e+15)) == 0 {
		goto aM
	}
	iN = base.I32_trunc_sat_f64_u(base.F64_add(bA, float64(-2.251799813685248e+15)))
eA:
	lf = base.I64_extend_i32_u(iN) | -2212217395085312
	eI = lf
	hc = lf
	goto aj
cF:
	lc = base.I64_reinterpret_f64(bA)
	if 18444492273895866367 < uint64(lc) {
		goto eB
	}
	ld = lc
eC:
	eI = O
	hc = ld
	goto aj
eB:
	ld = 9221120237041090560
	goto eC
aM:
	o8 = 0
	iL = Fn3674(m, o8, 4)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, _consts[124]))
	f8 = iL + o9
	le = base.I64_trunc_sat_f64_u(base.F64_abs(bA))
	*(*int64)(unsafe.Add(a, uint32(f8)+8)) = le
	*(*int32)(unsafe.Add(a, uint32(f8))) = base.F64_lt(bA, float64(0))
	if uint64(le) < 4294967296 {
		goto eD
	}
	iM = 2
eE:
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = iM
	iN = iL
	goto eA
eD:
	iM = 1
	goto eE
cJ:
	if base.F64_ge(bB, float64(0)) == 0 {
		goto eF
	}
	if base.F64_lt(bB, float64(4.294967296e+09)) != 0 {
		goto cK
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(bB, float64(2.251799813685248e+15)) == 0 {
		goto aN
	}
	if base.F64_lt(bB, float64(2.251804108652544e+15)) == 0 {
		goto aN
	}
	iQ = base.I32_trunc_sat_f64_u(base.F64_add(bB, float64(-2.251799813685248e+15)))
eG:
	lj = base.I64_extend_i32_u(iQ) | -2212217395085312
	eU = lj
	hd = lj
	goto ak
cI:
	lg = base.I64_reinterpret_f64(bB)
	if 18444492273895866367 < uint64(lg) {
		goto eH
	}
	lh = lg
eI:
	eU = K
	hd = lh
	goto ak
eH:
	lh = 9221120237041090560
	goto eI
aN:
	pa = 0
	iO = Fn3674(m, pa, 4)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, _consts[124]))
	f9 = iO + pb
	li = base.I64_trunc_sat_f64_u(base.F64_abs(bB))
	*(*int64)(unsafe.Add(a, uint32(f9)+8)) = li
	*(*int32)(unsafe.Add(a, uint32(f9))) = base.F64_lt(bB, float64(0))
	if uint64(li) < 4294967296 {
		goto eJ
	}
	iP = 2
eK:
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = iP
	iQ = iO
	goto eG
eJ:
	iP = 1
	goto eK
cM:
	if base.F64_ge(eq, float64(0)) == 0 {
		goto eL
	}
	if base.F64_lt(eq, float64(4.294967296e+09)) != 0 {
		goto cN
	}
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(eq, float64(2.251799813685248e+15)) == 0 {
		goto aO
	}
	if base.F64_lt(eq, float64(2.251804108652544e+15)) == 0 {
		goto aO
	}
	iT = base.I32_trunc_sat_f64_u(base.F64_add(eq, float64(-2.251799813685248e+15)))
eM:
	ln = base.I64_extend_i32_u(iT) | -2212217395085312
	e9 = ln
	he = ln
	goto al
cL:
	lk = base.I64_reinterpret_f64(eq)
	if 18444492273895866367 < uint64(lk) {
		goto eN
	}
	ll = lk
eO:
	e9 = H
	he = ll
	goto al
eN:
	ll = 9221120237041090560
	goto eO
aO:
	pc = 0
	iR = Fn3674(m, pc, 4)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, _consts[124]))
	ga = iR + pd
	lm = base.I64_trunc_sat_f64_u(base.F64_abs(eq))
	*(*int64)(unsafe.Add(a, uint32(ga)+8)) = lm
	*(*int32)(unsafe.Add(a, uint32(ga))) = base.F64_lt(eq, float64(0))
	if uint64(lm) < 4294967296 {
		goto eP
	}
	iS = 2
eQ:
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = iS
	iT = iR
	goto eM
eP:
	iS = 1
	goto eQ
cP:
	if base.F64_ge(ef, float64(0)) == 0 {
		goto eR
	}
	if base.F64_lt(ef, float64(4.294967296e+09)) != 0 {
		goto cQ
	}
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if base.F64_ge(ef, float64(2.251799813685248e+15)) == 0 {
		goto aP
	}
	if base.F64_lt(ef, float64(2.251804108652544e+15)) == 0 {
		goto aP
	}
	iW = base.I32_trunc_sat_f64_u(base.F64_add(ef, float64(-2.251799813685248e+15)))
eS:
	lr = base.I64_extend_i32_u(iW) | -2212217395085312
	fL = lr
	hf = lr
	goto am
cO:
	lo = base.I64_reinterpret_f64(ef)
	if 18444492273895866367 < uint64(lo) {
		goto eT
	}
	lp = lo
eU:
	fL = D
	hf = lp
	goto am
eT:
	lp = 9221120237041090560
	goto eU
aP:
	pe = 0
	iU = Fn3674(m, pe, 4)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, _consts[124]))
	gb = iU + pf
	lq = base.I64_trunc_sat_f64_u(base.F64_abs(ef))
	*(*int64)(unsafe.Add(a, uint32(gb)+8)) = lq
	*(*int32)(unsafe.Add(a, uint32(gb))) = base.F64_lt(ef, float64(0))
	if uint64(lq) < 4294967296 {
		goto eV
	}
	iV = 2
eW:
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = iV
	iW = iU
	goto eS
eV:
	iV = 1
	goto eW
m:
	lt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = lt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = h
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))))
	nd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = nd
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = base.I64_extend_i32_u(gc)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = uint8(gc)
	if uint32(gc) < 3 {
		aj = dZ
		ak = d0
		al = d1
		am = d2
		an = d3
		ao = d4
		ap = d5
		aq = d6
		ar = d7
		as = d8
		at = d9
		au = ea
		av = eb
		aw = ec
		ax = ed
		ah = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, l1)
	a = m.M
	aj = dZ
	ak = d0
	al = d1
	am = d2
	an = d3
	ao = d4
	ap = d5
	aq = d6
	ar = d7
	as = d8
	at = d9
	au = ea
	av = eb
	aw = ec
	ax = ed
	ah = ae
	goto b
ct:
	if fw&127 != 67 {
		goto eX
	}
	if fv&127 == 67 {
		goto eY
	}
eX:
	if fw == fv&255 {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 4607182418800017408
	goto m
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = t3
	iY = Fn3787(m, b+1928, b+1912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	if iY != 0 {
		goto e0
	}
	nc = float64(1)
e1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = nc
	if iY != 0 {
		aj = dZ
		ak = d0
		al = d1
		am = d2
		an = d3
		ao = d4
		ap = d5
		aq = d6
		ar = d7
		as = d8
		at = d9
		au = ea
		av = eb
		aw = ec
		ax = ed
		ah = ae
		goto b
	}
	goto m
eZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	ph = base.B2i32(base.I32_trunc_sat_f64_u(fc) != base.I32_trunc_sat_f64_u(fb))
	if base.I32_trunc_sat_f64_u(fc) != base.I32_trunc_sat_f64_u(fb) {
		goto e2
	}
	nb = float64(0)
e3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = nb
	if base.I32_trunc_sat_f64_u(fc) != base.I32_trunc_sat_f64_u(fb) {
		goto m
	}
	aj = dZ
	ak = d0
	al = d1
	am = d2
	an = d3
	ao = d4
	ap = d5
	aq = d6
	ar = d7
	as = d8
	at = d9
	au = ea
	av = eb
	aw = ec
	ax = ed
	ah = ae
	goto b
e2:
	nb = float64(1)
	goto e3
e0:
	nc = float64(0)
	goto e1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(eL)&9223372036854775807 {
		ge = 0
		goto e4
	}
	ng = float64(4.294967296e+09)
	hH = base.F64_copysign(base.F64_sub(eL, base.F64_mul(base.F64_trunc(base.F64_mul(eL, float64(2.3283064365386963e-10))), ng)), eL)
	if base.F64_lt(hH, float64(0)) != 0 {
		goto e5
	}
	nh = hH
e6:
	ge = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nh))
e4:
	bx = ge
	iZ = ge
	goto a3
e5:
	nh = base.F64_add(hH, ng)
	goto e6
a4:
	nj = ni
	goto a5
a6:
	fR = ni
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ue
	Fn1523(m, b+3888, b+1816)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	i0 = b + 3888
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(eW)&9223372036854775807 {
		gf = 0
		goto e7
	}
	nl = float64(4.294967296e+09)
	hK = base.F64_copysign(base.F64_sub(eW, base.F64_mul(base.F64_trunc(base.F64_mul(eW, float64(2.3283064365386963e-10))), nl)), eW)
	if base.F64_lt(hK, float64(0)) != 0 {
		goto e8
	}
	nm = hK
e9:
	gf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nm))
e7:
	i1 = gf
	i2 = gf
	goto bc
e8:
	nm = base.F64_add(hK, nl)
	goto e9
bd:
	nn = float64(1)
	goto be
aQ:
	lC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = lC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = h
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))))
	nu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = nu
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = base.I64_extend_i32_u(gl)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = uint8(gl)
	if uint32(gl) < 3 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	Fn3723(m, l1)
	a = m.M
fa:
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = uu
	dL = i6
	dO = gk
	c7 = nt
	dr = lB
	goto bj
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = us
	pv = Fn3680(m, b+1784)
	a = m.M
	gj = 0
	if pv == gj {
		gm = gj
		eg = z
		hN = fd
		hj = eV
		goto Q
	}
	i6 = gj
	gk = z
	nt = fd
	lB = eV
	goto aQ
P:
	gi = 1
	ns = float64(0)
	if base.F64_gt(fe, ns)|base.F64_lt(fe, ns) == gi {
		i6 = gi
		gk = gh
		nt = fe
		lB = hi
		goto aQ
	}
	gm = gi
	eg = gh
	hN = fe
	hj = hi
	goto Q
o:
	pr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if pr != 9 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = uj
	Fn1996(m, b+4784, b+1752)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
fc:
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if uo != 1 {
		goto fd
	}
	i3 = b + 4784
fe:
	eX = *(*float64)(unsafe.Add(a, uint32(i3)))
	if base.F64_lt(base.F64_abs(eX), float64(9.223372036854776e+18)) == 0 {
		goto ff
	}
	i4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eX))
	i5 = z
fg:
	lA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = lA
	if i4&base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fR)) != 0 {
		goto fh
	}
	hM = float64(0)
fi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hM
	gh = i5
	fe = hM
	hi = lA
	goto P
bf:
	if hh == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = uh
	pq = Fn3680(m, b+1800)
	a = m.M
	if pq != 0 {
		goto bg
	}
	goto o
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ul
	Fn3806(m, b+3872, b+1768, 48512, 1320704)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = un
	goto fc
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = uq
	Fn1523(m, b+3856, b+1736)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	i3 = b + 3856
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(eX)&9223372036854775807 {
		gg = 0
		goto fj
	}
	nq = float64(4.294967296e+09)
	hL = base.F64_copysign(base.F64_sub(eX, base.F64_mul(base.F64_trunc(base.F64_mul(eX, float64(2.3283064365386963e-10))), nq)), eX)
	if base.F64_lt(hL, float64(0)) != 0 {
		goto fk
	}
	nr = hL
fl:
	gg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nr))
fj:
	i4 = gg
	i5 = gg
	goto fg
fk:
	nr = base.F64_add(hL, nq)
	goto fl
fh:
	hM = float64(1)
	goto fi
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = uE
	Fn1317(m, b+3792, l1, b+1640)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto R
bl:
	if dr == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = uC
	pC = Fn3680(m, b+1656)
	a = m.M
	if pC != 0 {
		goto R
	}
	goto p
bm:
	if gp&255 == 0 {
		fz = r
		fA = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c7
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bv
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = h
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = uK
	pG = Fn3680(m, b+1592)
	a = m.M
	if pG == 0 {
		fz = r
		fA = s
		goto i
	}
	goto bn
bo:
	if i9 == 6 {
		goto fm
	}
	nA = float64(0)
fn:
	hP = nA
	goto bp
fm:
	nA = float64(1)
	goto fn
S:
	pP = *(*int32)(unsafe.Add(a, _consts[159]))
	jg = pP + jf*164 + -164
	jh = b + 2748
	if jh == 0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	ct = gq
	bQ = e0
	cu = es
	cv = et
	cw = dP
	cK = dr
	c0 = c7
	eu = dL
	cx = bC
	cy = dO
	cz = bx
	cA = bs
	cB = aQ
	c1 = bo
	cC = bt
	cD = bq
	cE = br
	cF = bu
	cG = bv
	cH = aF
	c2 = aG
	bF = aE
	cL = aj
	cM = ak
	cN = al
	cO = am
	cP = an
	cQ = ao
	cR = ap
	cS = aq
	cT = ar
	cU = as
	cV = at
	cW = au
	cX = av
	cY = aw
	cZ = ax
	cI = ah
	bz = t
	ai = c
	cJ = q
	bw = h
	ji = 0
	goto M
bu:
	pO = *(*int32)(unsafe.Add(a, _consts[157]))
	jf = pO
	goto S
bs:
	e1 = gs << 1
	goto bt
fo:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int64)(unsafe.Add(a, uint32(bz))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bw
	nM = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[240])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = nM
	l5 = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[241]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = l5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = l5
	goto l
u:
	*(*int64)(unsafe.Add(a, uint32(bz))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bw
	nL = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[242])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = nL
	l4 = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[243]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = l4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = l4
	goto l
cg:
	*(*int64)(unsafe.Add(a, uint32(bz))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bw
	nK = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[244])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = nK
	lZ = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[245]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = lZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lZ
	goto l
b7:
	pZ = 0
	vm = *(*int64)(unsafe.Add(a, _consts[246]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = vm
	vn = *(*int64)(unsafe.Add(a, _consts[247]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = vn
	*(*int64)(unsafe.Add(a, uint32(bz))) = 37
	p0 = *(*int32)(unsafe.Add(a, _consts[157]))
	jn = -1
	*(*int32)(unsafe.Add(a, _consts[157])) = p0 + jn
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1040)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = base.I64_extend_i32_u(gu) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bw
	zn = *(*float64)(unsafe.Add(a, uint32(ai)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = zn
	if 1 < uint32((gu+jn)&255) {
		goto fp
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	nJ = float64(0)
	if base.F64_gt(nI, nJ)|base.F64_lt(nI, nJ) != 1 {
		goto D
	}
	c9 = p
	da = ct
	db = bQ
	dc = cu
	dd = cv
	de = cw
	ds = cK
	dI = c0
	eh = eu
	df = cx
	dg = cy
	dh = cz
	di = cA
	c5 = cB
	c8 = c1
	dj = cC
	dk = cD
	dl = cE
	dm = cF
	dn = cG
	do = cH
	dJ = c2
	c6 = bF
	dt = cL
	du = cM
	dv = cN
	dw = cO
	dx = cP
	dy = cQ
	dz = cR
	dA = cS
	dB = cT
	dC = cU
	dD = cV
	dE = cW
	dF = cX
	dG = cY
	dH = cZ
	dp = cI
	bR = bz
	by = ai
	dq = cJ
	bO = bw
	goto h
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = u0
	Fn3806(m, b+3696, b+1400, 48512, 1335968)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = u2
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = u5
	Fn1523(m, b+3672, b+1368)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	jj = b + 3672
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	if 9218868437227405311 < base.I64_reinterpret_f64(eY)&9223372036854775807 {
		gt = 0
		goto fq
	}
	nB = float64(4.294967296e+09)
	hQ = base.F64_copysign(base.F64_sub(eY, base.F64_mul(base.F64_trunc(base.F64_mul(eY, float64(2.3283064365386963e-10))), nB)), eY)
	if base.F64_lt(hQ, float64(0)) != 0 {
		goto fr
	}
	nC = hQ
fs:
	gt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nC))
fq:
	ev = gt
	jk = gt
	goto cd
fr:
	nC = base.F64_add(hQ, nB)
	goto fs
ce:
	jl = base.I32_wrap_i64(lO)
	if jl&-129 != 67 {
		goto ft
	}
	if fx&127 == 67 {
		goto fu
	}
ft:
	if jl != fx {
		goto j
	}
	if base.I32_trunc_sat_f64_u(nE) != base.I32_trunc_sat_f64_u(hR) {
		goto j
	}
	goto t
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = vb
	pV = Fn3787(m, b+1352, b+1336)
	a = m.M
	if pV != 0 {
		goto t
	}
	goto j
cf:
	jm = base.I32_wrap_i64(lP)
	if jm&-129 != 67 {
		goto fv
	}
	if fy&127 == 67 {
		goto fw
	}
fv:
	if jm != fy {
		goto k
	}
	if base.I32_trunc_sat_f64_u(nF) != base.I32_trunc_sat_f64_u(hS) {
		goto k
	}
	goto u
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = vf
	pW = Fn3787(m, b+1320, b+1304)
	a = m.M
	if pW != 0 {
		goto u
	}
	goto k
ch:
	nH = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[244])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = nH
	lU = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[245]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = lU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lU
	goto l
D:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = 37
	*(*int64)(unsafe.Add(a, uint32(ai)+1032)) = 4607182418800017408
	p3 = 2
	*(*uint8)(unsafe.Add(a, uint32(ai)+1040)) = uint8(p3)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	gv = eu & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(gv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	vq = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = vq
	vr = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = vr
	Fn3806(m, b+4768, b+1512, 84560, 1336112)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(gv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lW
	Fn3806(m, b+3592, b+1496, 84576, 1336184)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = hl
	lX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = lX
	lY = 4684361812878032896
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(gv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hm
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lX
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = vv
	Fn2469(m, b+3560, b+1480, b+1464, b+1448, b+1432)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	c9 = p
	da = ct
	db = bQ
	dc = cu
	dd = cv
	de = cw
	ds = cK
	dI = c0
	eh = eu
	df = cx
	dg = cy
	dh = cz
	di = cA
	c5 = cB
	c8 = c1
	dj = cC
	dk = cD
	dl = cE
	dm = cF
	dn = cG
	do = cH
	dJ = c2
	c6 = bF
	dt = cL
	du = cM
	dv = cN
	dw = cO
	dx = cP
	dy = cQ
	dz = cR
	dA = cS
	dB = cT
	dC = cU
	dD = cV
	dE = cW
	dF = cX
	dG = cY
	dH = cZ
	dp = cI
	bR = bz
	by = ai
	dq = cJ
	bO = bw
	goto h
fp:
	if gu&255 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c0
	p1 = eu & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(p1)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bw
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = vp
	p2 = Fn3680(m, b+1528)
	a = m.M
	if p2 != 0 {
		c9 = p
		da = ct
		db = bQ
		dc = cu
		dd = cv
		de = cw
		ds = cK
		dI = c0
		eh = eu
		df = cx
		dg = cy
		dh = cz
		di = cA
		c5 = cB
		c8 = c1
		dj = cC
		dk = cD
		dl = cE
		dm = cF
		dn = cG
		do = cH
		dJ = c2
		c6 = bF
		dt = cL
		du = cM
		dv = cN
		dw = cO
		dx = cP
		dy = cQ
		dz = cR
		dA = cS
		dB = cT
		dC = cU
		dD = cV
		dE = cW
		dF = cX
		dG = cY
		dH = cZ
		dp = cI
		bR = bz
		by = ai
		dq = cJ
		bO = bw
		goto h
	}
	goto D
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	jo = eh & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(jo)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = vL
	Fn3806(m, b+3544, b+1096, 172368, 1336256)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(jo)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l8
	Fn2488(m, b+3528, b+1080)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto s
b4:
	if gw&255 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	qb = eh & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(qb)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = vJ
	qc = Fn3680(m, b+1112)
	a = m.M
	if qc == 0 {
		goto s
	}
	goto ad
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = vW
	Fn1559(m, b+3464, b+1032, 96528, b+1016, 1336472, 1)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	vX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	mf = int64(*(*uint8)(unsafe.Add(a, uint32(ei))))
	*(*int64)(unsafe.Add(a, uint32(bR))) = mf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bO
	zv = *(*float64)(unsafe.Add(a, uint32(ej)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = zv
	if mf != 0 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	Fn3694(m, 42, 85048)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto f
fx:
	mg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mg
	mh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mg
	Fn1559(m, b+3448, b+1000, 85752, b+984, 1336544, 1)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	qm = 0
	jp = *(*int32)(unsafe.Add(a, _consts[157]))
	jq = jp + 1
	*(*int32)(unsafe.Add(a, _consts[157])) = jq
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = v2
	qn = *(*int32)(unsafe.Add(a, _consts[158]))
	if jp < qn {
		ju = jq
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bO
	qo = 0
	jr = *(*int32)(unsafe.Add(a, _consts[157]))
	gx = *(*int32)(unsafe.Add(a, _consts[158]))
	if jr <= gx {
		js = gx
		goto fy
	}
	gy = gx
fz:
	if gy != 0 {
		goto fA
	}
	e2 = 8
fB:
	if e2 < jr {
		gy = e2
		goto fz
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = e2
	js = e2
fy:
	qp = 0
	qq = *(*int32)(unsafe.Add(a, _consts[159]))
	jt = Fn1423(m, qq, js*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[159])) = jt
	if jt != 0 {
		goto fC
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	qs = *(*int32)(unsafe.Add(a, _consts[159]))
	jv = qs + ju*164 + -164
	jw = b + 2748
	if jw == 0 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(jv)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	bG = eP
	bK = eA
	bL = eB
	bM = ei
	bN = ej
	bS = c9
	bT = da
	bU = db
	bV = dc
	bW = dd
	bX = de
	ca = ds
	cq = dI
	e3 = eh
	bY = df
	bZ = dg
	b0 = dh
	b1 = di
	bD = c5
	bP = c8
	b2 = dj
	b3 = dk
	b4 = dl
	bE = dm
	b5 = dn
	b6 = do
	cr = dJ
	b7 = c6
	cb = dt
	cc = du
	cd = dv
	ce = dw
	cf = dx
	cg = dy
	ch = dz
	ci = dA
	cj = dB
	ck = dC
	cl = dD
	cm = dE
	cn = dF
	co = dG
	cp = dH
	b8 = dp
	bH = bR
	b9 = by
	bI = dq
	bJ = bO
	gz = 0
	goto N
fC:
	qr = *(*int32)(unsafe.Add(a, _consts[157]))
	ju = qr
	goto aR
fA:
	e2 = gy << 1
	goto fB
fD:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	qO = 0
	qP = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = qP + -1
	w0 = *(*int64)(unsafe.Add(a, _consts[246]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = w0
	w1 = *(*int64)(unsafe.Add(a, _consts[247]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = w1
	eD = i
	goto b2
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = v6
	Fn2465(m, b+3400, b+952)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	zx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	hT = zx
	hp = v9
	goto b0
ac:
	ml = *(*int64)(unsafe.Add(a, uint32(bE)))
	if bD&255 != 72 {
		goto fE
	}
	if ml != 1 {
		goto E
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if base.F64_gt(ff, float64(-1)) == 0 {
		goto aS
	}
	if base.F64_lt(ff, float64(4.294967296e+09)) == 0 {
		goto aS
	}
	eQ = dW
	eC = base.I32_trunc_sat_f64_u(ff)
fF:
	if 2147483646 < uint32(eC) {
		goto aT
	}
	if base.F64_ne(ff, base.F64_convert_i32_u(eC)) != 0 {
		goto aT
	}
	qz = *(*int32)(unsafe.Add(a, uint32(fB)))
	if uint32(qz) <= uint32(eC) {
		goto F
	}
	qA = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if uint32(qA) <= uint32(eC) {
		goto F
	}
	qB = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	eJ = *(*int64)(unsafe.Add(a, uint32(bI+qB+eC<<3)))
	if eJ == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(eJ) {
		goto fG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eJ
G:
	wx = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = wy
	qF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if qF != 0 {
		goto fH
	}
	mn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mn
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = base.F64_convert_i32_u(jx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mn
	wz = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = wz
	Fn2157(m, b+3368, b+728, eC)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	wA = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = wB
fH:
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wD
	dX = eQ
H:
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mp
	Fn3806(m, b+3288, b+712, 145392, 1336832)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mr
	Fn1312(m, b+3272, b+696)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	wE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = wF
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if qJ != 9 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = wH
	Fn1998(m, b+3256, b+664)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	wI = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wJ
fJ:
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = wP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = wR
	Fn3806(m, b+3224, b+648, 3152, 1336976)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = mt
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ms
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = wX
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dQ
	Fn488(m, b+3160, l1, b+632, b+616, b+600, b+584, b+568, b+552, b+536)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wZ
	zz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	nR = base.F64_add(zz, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = nR
	mu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = mu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = nR
	*(*int64)(unsafe.Add(a, uint32(bE))) = mu
	dW = dX
	goto bY
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = we
	qx = Fn3800(m, b+936, b+920)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	if qx != -1 {
		goto b1
	}
	goto ac
F:
	mm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mm
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = wu
	Fn2471(m, b+3304, b+792, b+776)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	wv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ww
	dX = dW
	goto H
fE:
	if bD&127 != 67 {
		goto E
	}
	if ml != 1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = wo
	Fn1679(m, b+3320, b+824, b+808)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	wp = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wq
	dX = dW
	goto H
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	if base.F64_gt(ff, float64(0)) != 0 {
		goto fK
	}
	gA = 0
fL:
	eQ = gA
	eC = gA
	goto fF
fK:
	gA = -1
	goto fL
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = wi
	Fn2471(m, b+3336, b+760, b+744)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	wj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wk
	dX = eQ
	goto H
fG:
	if eJ&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eQ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
		jy = b + 3384
		*(*int64)(unsafe.Add(a, uint32(jy)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jy))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(eJ)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = int64(uint64(eJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3384)) = base.F64_convert_i32_u(base.I32_wrap_i64(eJ))
	goto G
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = wL
	Fn3806(m, b+3240, b+680, 48496, 1336904)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	wM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = wN
	goto fJ
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	jz = 1
	fC = e3 & jz
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w5
	Fn1559(m, b+3144, b+904, 85752, b+888, 1337048, jz)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = w7
	*(*int64)(unsafe.Add(a, uint32(bG))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bJ
	mw = int64(*(*uint8)(unsafe.Add(a, uint32(bK))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = mw
	zB = *(*float64)(unsafe.Add(a, uint32(bL)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = zB
	if mw != 0 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	Fn3694(m, 42, 85048)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	goto f
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = xb
	Fn1559(m, b+3128, b+872, 96528, b+856, 1337120, 1)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	xc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = xd
	if gz == 0 {
		aR = eD
		aS = bG
		aT = bK
		aU = bL
		aV = bM
		aW = bN
		aX = bS
		aY = bT
		aZ = bU
		a0 = bV
		a1 = bW
		aI = bX
		aD = ca
		aC = cq
		jA = e3
		a2 = bY
		a3 = bZ
		a4 = b0
		aJ = b1
		a5 = bD
		bp = bP
		aK = b2
		aL = b3
		aM = b4
		a6 = bE
		aN = b5
		aO = b6
		aP = cr
		aB = b7
		a9 = cb
		ba = cc
		bb = cd
		bc = ce
		bd = cf
		be = cg
		bf = ch
		bg = ci
		bh = cj
		bi = ck
		bj = cl
		bk = cm
		bl = cn
		bm = co
		bn = cp
		a7 = b8
		az = bH
		af = b9
		aA = bI
		ay = bJ
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bJ
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = xf
	Fn3692(m, b+840)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	goto f
bB:
	zF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(az))) = 2
	jD = base.I32_trunc_sat_f64_u(zF)
	if jD != 0 {
		goto fN
	}
	nU = float64(1)
fO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = nU
	if jD != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	jE = int32(*(*uint8)(unsafe.Add(a, _consts[248])))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jE<<1)+uint32(_consts[210]))))
	gB = jE * 12
	fD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[211])))
	q0 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[212])))
	if uint32(q0) <= uint32(fD) {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[211]))) = fD + jF
	q1 = *(*int32)(unsafe.Add(a, _consts[213]))
	q2 = 72
	*(*uint8)(unsafe.Add(a, uint32(q1+int32(uint32(fD)>>4)))) = uint8(q2)
	e5 = fD
fQ:
	q4 = 0
	jG = *(*int32)(unsafe.Add(a, _consts[124]))
	fE = jG + e5
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = q4
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = 4
	jH = e5 + 16
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = jH
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	base.MemoryFill(m, jG+jH, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(aA+e5))) = 0
	nV = base.F64_convert_i32_u(e5)
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = nV
	hq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = hq
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = xg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = hq
	goto U
fN:
	nU = float64(0)
	goto fO
fP:
	q3 = Fn3696(m, jF, 72)
	a = m.M
	e5 = q3
	goto fQ
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = xi
	Fn2465(m, b+3104, b+520)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	xj = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	zI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	hU = zI
	hr = xl
	goto bF
W:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if jI != 72 {
		goto fR
	}
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if xr != 1 {
		goto I
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.F64_gt(fg, float64(-1)) == 0 {
		goto aU
	}
	if base.F64_lt(fg, float64(4.294967296e+09)) == 0 {
		goto aU
	}
	eR = dS
	eE = base.I32_trunc_sat_f64_u(fg)
fS:
	if 2147483646 < uint32(eE) {
		goto aV
	}
	if base.F64_ne(fg, base.F64_convert_i32_u(eE)) != 0 {
		goto aV
	}
	zK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	jJ = base.I32_trunc_sat_f64_u(zK)
	gD = aA + jJ
	ra = *(*int32)(unsafe.Add(a, uint32(gD)))
	if uint32(ra) <= uint32(eE) {
		goto J
	}
	rb = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	if uint32(rb) <= uint32(eE) {
		goto J
	}
	rc = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	eK = *(*int64)(unsafe.Add(a, uint32(aA+rc+eE<<3)))
	if eK == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(eK) {
		goto fT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = eK
K:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mC
	xL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = xL
	if base.I32_wrap_i64(mC) != 0 {
		goto fU
	}
	mD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(jJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mD
	xM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = xM
	Fn2157(m, b+3072, b+376, eE)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	xN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = xO
fU:
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xQ
	ek = eR
L:
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = mF
	fN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fN
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = xS
	Fn2464(m, b+4448, b+360, b+344, b+328)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	ri = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ri == 0 {
		goto fV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 4607182418800017408
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = xU
	Fn3806(m, b+2976, b+312, 177168, 1337192)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = mG
	xV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = xV
	if base.I32_wrap_i64(mG) != 32 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = xZ
	Fn1574(m, b+2960, b+232, b+216)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = x1
fY:
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = yb
fZ:
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = yd
	zM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	nY = base.F64_add(zM, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = nY
	mJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = mJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = mJ
	dS = ek
	goto bD
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = xq
	q8 = Fn3800(m, b+504, b+488)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	if q8 != -1 {
		c3 = dS
		goto q
	}
	goto W
J:
	mB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mB
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = xI
	Fn2471(m, b+3008, b+440, b+424)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xK
	ek = dS
	goto L
fR:
	if jI&-129 != 67 {
		goto I
	}
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if xy != 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = xC
	Fn1679(m, b+3024, b+472, b+456)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	xD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xE
	ek = dS
	goto L
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	if base.F64_gt(fg, float64(0)) != 0 {
		goto f0
	}
	gC = 0
f1:
	eR = gC
	eE = gC
	goto fS
f0:
	gC = -1
	goto f1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = xv
	Fn2471(m, b+3040, b+408, b+392)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	xw = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xx
	ek = eR
	goto L
fT:
	if eK&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eR
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
		jK = b + 3088
		*(*int64)(unsafe.Add(a, uint32(jK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(eK)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(eK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(eK))
	goto K
fV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 2
	zL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	jL = base.I32_trunc_sat_f64_u(zL)
	if jL != 0 {
		goto f2
	}
	nX = float64(0)
f3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = nX
	if jL == 0 {
		goto fZ
	}
	goto fW
f2:
	nX = float64(1)
	goto f3
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x3
	Fn3806(m, b+2944, b+296, 56920, 1686464)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mI
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x7
	Fn2464(m, b+2928, b+280, b+264, b+248)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = x9
	goto fY
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	if 9218868437227405311 < base.I64_reinterpret_f64(eM)&9223372036854775807 {
		gE = 0
		goto f4
	}
	n0 = float64(4.294967296e+09)
	hV = base.F64_copysign(base.F64_sub(eM, base.F64_mul(base.F64_trunc(base.F64_mul(eM, float64(2.3283064365386963e-10))), n0)), eM)
	if base.F64_lt(hV, float64(0)) != 0 {
		goto f5
	}
	n1 = hV
f6:
	gE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n1))
f4:
	dN = gE
	jM = gE
	goto bI
f5:
	n1 = base.F64_add(hV, n0)
	goto f6
bJ:
	n2 = float64(1)
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ym
	Fn1523(m, b+2848, b+152)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	jO = b + 2848
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	if 9218868437227405311 < base.I64_reinterpret_f64(eZ)&9223372036854775807 {
		gF = 0
		goto f7
	}
	n3 = float64(4.294967296e+09)
	hX = base.F64_copysign(base.F64_sub(eZ, base.F64_mul(base.F64_trunc(base.F64_mul(eZ, float64(2.3283064365386963e-10))), n3)), eZ)
	if base.F64_lt(hX, float64(0)) != 0 {
		goto f8
	}
	n4 = hX
f9:
	gF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n4))
f7:
	dY = gF
	jP = gF
	goto bP
f8:
	n4 = base.F64_add(hX, n3)
	goto f9
g:
	rz = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+3216)) = uint8(rz)
	*(*int64)(unsafe.Add(a, uint32(af)+3208)) = 0
	zR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(af)+3272)) = zR
	mR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = mR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = mR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ay
	mS = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*uint8)(unsafe.Add(a, uint32(af)+3280)) = uint8(mS)
	if uint32(base.I32_wrap_i64(mS)) < 3 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	Fn3723(m, l1)
	a = m.M
ga:
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = yy
	e6 = eF
	goto Z
X:
	mP = 37
	*(*int64)(unsafe.Add(a, uint32(az))) = mP
	mQ = 0
	*(*int64)(unsafe.Add(a, uint32(af)+3208)) = mQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ay
	rx = 1
	*(*uint8)(unsafe.Add(a, uint32(e4)+3216)) = uint8(rx)
	*(*int64)(unsafe.Add(a, uint32(aB))) = mP
	*(*int64)(unsafe.Add(a, uint32(af)+3272)) = mQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ay
	ry = 7
	*(*uint8)(unsafe.Add(a, uint32(e4)+3280)) = uint8(ry)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	zQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	Fn3723(m, base.I32_trunc_sat_f64_u(zQ))
	a = m.M
	e6 = gH
	goto Z
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	if 9218868437227405311 < base.I64_reinterpret_f64(eN)&9223372036854775807 {
		gG = 0
		goto gb
	}
	n5 = float64(4.294967296e+09)
	hY = base.F64_copysign(base.F64_sub(eN, base.F64_mul(base.F64_trunc(base.F64_mul(eN, float64(2.3283064365386963e-10))), n5)), eN)
	if base.F64_lt(hY, float64(0)) != 0 {
		goto gc
	}
	n6 = hY
gd:
	gG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n6))
gb:
	eF = gG
	jQ = gG
	goto bS
gc:
	n6 = base.F64_add(hY, n5)
	goto gd
bT:
	jR = base.I32_wrap_i64(mM)
	if jR&-129 != 67 {
		goto ge
	}
	if fF&127 == 67 {
		goto gf
	}
ge:
	if jR != fF {
		goto g
	}
	if base.I32_trunc_sat_f64_u(n7) == base.I32_trunc_sat_f64_u(hZ) {
		goto Y
	}
	goto g
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ys
	ru = Fn3787(m, b+120, b+104)
	a = m.M
	if ru == 0 {
		goto g
	}
	goto Y
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = yw
	Fn1514(m, b+2816, b+88)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	goto bV
r:
	*(*int64)(unsafe.Add(a, uint32(az))) = 37
	yB = int64(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[184]))))
	*(*int64)(unsafe.Add(a, uint32(aB))) = yB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ay
	zS = *(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[185])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = zS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yF
	Fn889(m, b+2800, l1, b+56, b+40)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	goto aa
bW:
	if aD == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ay
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = yA
	rA = Fn3680(m, b+72)
	a = m.M
	if rA != 0 {
		goto aa
	}
	goto r
by:
	jS = int32(yG)
	m.G0 = b
	jT = *(*int32)(unsafe.Add(a, uint32(jS+4)))
	gI = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = b + 2748
	jV = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	if jV == 0 {
		goto aW
	}
	if jU == 0 {
		goto aW
	}
	rE = *(*int32)(unsafe.Add(a, uint32(gI)))
	if rE == jU {
		goto gg
	}
	gJ = 0
gh:
	if gJ != 0 {
		zT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		rF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
		rG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
		rH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
		rI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
		yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
		yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
		yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		rJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		zU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		rK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))))
		rL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		rM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		rN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		rO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		rP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		zV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		rQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
		rR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		rS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		rT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		rU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		rV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
		zW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		rW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		rX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		rY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		rZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		r0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		r1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		r2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		r3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		r4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		r5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		r6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		r7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		r8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		r9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		sa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		sb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		h0 = gJ
		e = sa
		d = sb
		f = r9
		g = r8
		i = r7
		j = r6
		k = r5
		l = r4
		n = r3
		o = r2
		p = r1
		r = r0
		s = rZ
		u = rY
		v = rX
		w = rW
		x = yW
		y = zW
		dT = rV
		B = rT
		z = rU
		G = rS
		R = rR
		S = rQ
		aa = zV
		T = rP
		U = rO
		V = rN
		W = rM
		X = rL
		ab = rK
		ac = zU
		ad = rJ
		D = yV
		H = yU
		K = yT
		O = yS
		Y = yR
		E = yQ
		I = yP
		L = yO
		P = yN
		Z = yM
		C = yL
		F = yK
		J = yJ
		N = yI
		Q = yH
		c4 = rI
		eO = rH
		fh = rG
		fi = rF
		fQ = zT
		fS = jT
		goto aX
	}
	Fn21(m, gI, jT)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	gJ = jV
	goto gh
bw:
	mV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mV
	*(*int64)(unsafe.Add(a, uint32(l0))) = mV
	goto bx
}
