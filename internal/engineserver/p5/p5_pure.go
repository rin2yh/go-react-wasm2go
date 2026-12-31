package p5

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p4"
	"unsafe"
)

func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aJ, h1, b, cb, eb, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, bG, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, P, c, e, f, g, bH, bI, bN, b1, b2, ec int32
	var h2, h3, h4, T, h5, h6, h7, Q, R, h8, h9, ia, S, ib, ic, id int32
	var U, V, ie, ig, ih, ii, cQ, ij, cc, ik, il, aR, ed, cR, im, in int32
	var io, ee, ef, eg, eh, cS, ip, cT, cU, iq, ir, is, it, iu, iv, cd int32
	var ce, cV, ei, ej, ek, aP, bD, iw, ix, el, em, en, cW, iy, cX, cY int32
	var iz, iA, cf, eo, ep, eq, cZ, iB, er, es, iC, iD, c0, c1, c2, et int32
	var eu, ev, ew, c3, ct, ex, iE, ey, c4, b3, bP, ez, c5, iF, iG, iH int32
	var iI, iJ, iK, iL, aN, cg, iM, iN, iO, iP, iQ, iR, iS, iT, c6, b4 int32
	var bQ, iU, iV, iW, iX, iY, iZ, i0, bB, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, eA, eB, eC, c7, je, c8, c9, jf, jg, ch int32
	var eD, eE, eF, da, jh, eG, eH, ji, jj, db, dc, dd, eI, eJ, eK, eL int32
	var de, cu, eM, eN, bE, jk, jl, df, b5, bR, eO, dg, jm, jn, jo, jp int32
	var jq, jr, js, aT, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, cv, jN, jO, jP, jQ, eP, jR, jS int32
	var jT, dh, eQ, eR, jU, jV, eS, eT, eU, ai, aj, ak, al, aa, am, an int32
	var ao, ap, aq, ar, as, at, ab, ac, au, bO, av, aw, ad, Z, ax, ay int32
	var az, ae, aA, aB, af, ag, aC, X, Y, aG, aD, aE, ah, aH, di, aK int32
	var eV, jW, jX, jY, aM, eW, eX, eY, dj, jZ, eZ, e0, j0, j1, dk, dl int32
	var dm, e1, e2, e3, e4, dn, cw, e5, j2, e6, e7, do, b6, bS, e8, dp int32
	var j3, j4, j5, j6, j7, j8, j9, ka, aO, cx, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, kk, kl, km, kn, e9, fa, dq, cy, ko, kp, kq, ci, cz int32
	var fb, kr, fc, ks, dr, fd, fe, kt, ku, ff, fg, fh, fi, ds, cA, kv int32
	var kw, kx, b7, b8, fj, ky, fk, kz, dt, fl, fm, kA, kB, fn, fo, kC int32
	var fp, kD, du, fq, fr, kE, fs, kF, kG, kH, kI, kJ, kK, kL, ft, fu int32
	var kM, kN, fv, dv, dw, cj, fw, kO, kP, fx, kQ, fy, kR, fz, fA, aQ int32
	var kS, kT, dx, kU, kV, kW, cB, kX, dy, kY, kZ, k0, cC, k1, k2, fB int32
	var fC, dz, cD, k3, k4, k5, ck, cE, fD, k6, fE, k7, dA, fF, fG, k8 int32
	var k9, fH, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int32
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, cl, lx, dB, ly, lz, lA, cF int32
	var lB, lC, lD, lE, lF, lG, lH, fI, dC, lI, lJ, lK, lL, dD, fJ, bC int32
	var lM, lN, fK, fL, fM, dE, lO, dF, dG, lP, lQ, cm, fN, fO, fP, dH int32
	var lR, fQ, fR, lS, lT, dI, dJ, dK, fS, fT, fU, fV, dL, cG, fW, lU int32
	var fX, dM, b9, bT, fY, dN, lV, lW, lX, lY, lZ, l7, l8, aU, l9, ma int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, bF, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, aS, bx, by, aV, aW, ms, mt, fZ, mu, mv int32
	var mw, f0, mx, dO, my, mz, mA, cH, ca, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, f1, dP, mL, mM, mN, mO, f2, f3, dQ, f4, f5, mP, dR int32
	var mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl int32
	var nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int32
	var f6, O, W, nx, ny, nz, nA, nB, f7, nC, nD, nE, nF, nG, dS, f8 float64
	var dT, cn, nH, nI, nJ, nK, co, nL, cp, nM, f9, ga, gb, nN, gc, nO float64
	var nP, bU, nQ, nR, nS, nT, nU, gd, nV, nW, aF, ge, aI, nX, nY, nZ float64
	var n0, cq, n1, n2, bJ, bK, bL, gf, gg, gh, gi, dU, gj, gk, gl, gm float64
	var dV, n3, bM, n4, n5, n6, n7, gn, gp, gq, gr, gs, dW, dX, dY, n8 float64
	var n9, oa, ob, cr, oc, od, oe, of, gt, bz, bA, og, oh, cI, gu, oi float64
	var gv, gw, gx, gy, dZ, oj, d, ok float64
	var aL, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, cJ, oy int64
	var oz, oA, cK, oB, oC, oD, oE, oF, oG, oH, gz, gA, oI, oJ, gB, bV int64
	var gC, gD, oK, oL, oM, oN, oO, gE, gF, cs, gG, oP, oQ, oR, oS, oT int64
	var oU, oV, gH, oW, oX, oY, oZ, o0, o1, gI, o2, o3, o4, o5, cL, o6 int64
	var bW, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl int64
	var pm, pn, po, gJ, gK, pp, gL, pq, pr, ps, pt, pu, pv, pw, px, py int64
	var pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO int64
	var pP, pQ, pR, pS, pT, pU, pV, pW, bX, pX, pY, pZ, p0, p1, p2, p3 int64
	var p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, gM, gN, qf, gO, qg int64
	var qh, qi, qj, qk, gP, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv int64
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL int64
	var qM, qN, qO, qP, gQ, qQ, qR, qS, qT, qU, qV, gR, qW, qX, qY, qZ int64
	var q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, gS, re int64
	var rf, rg, rh, ri, rj, gT, gU, rk, rl, rm, rn, ro, bY, rp, rq, rr int64
	var rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, gV int64
	var gW, rH, gX, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU int64
	var rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa int64
	var sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, gY, sp int64
	var sq, sr, ss, st, su, gZ, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE int64
	var sF, sG, sH, sI, sJ, sK, sL, sM, d0, d1, g0, sN, sO, sP, sQ, sR int64
	var sS, sT, sU, sV, g1, sW, sX, sY, sZ, s0, s1, s2, g2, s3, s4, s5 int64
	var s6, s7, s8, s9, g3, ta, tb, tc, td, te, tf, tg, g4, bZ, g5, th int64
	var ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, d2, tv, tw int64
	var tx, ty, tz, tA, d3, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL int64
	var tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1 int64
	var t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, g6, g7, uf int64
	var ug, g8, g9, ha, hb, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur int64
	var us, ut, uu, uv, uw, hc, hd, he, hf, hg, cM, hh, hi, ux, uy, hj int64
	var hk, hl, hm, hn, cN, ho, uz, uA, hp, hq, hr, hs, ht, cO, hu, hv int64
	var hw, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, hx, uO int64
	var uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4 int64
	var u5, u6, u7, u8, u9, va, vb, vc, vd, ve, hy, hz, hA, vf, vg, d4 int64
	var vh, vi, hB, hC, vj, vk, hD, vl, vm, d5, vn, vo, vp, vq, vr, vs int64
	var vt, hE, hF, hG, hH, hI, cP, hJ, vu, vv, vw, vx, vy, vz, vA, vB int64
	var vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, hK, vP, vQ int64
	var vR, vS, vT, vU, vV, vW, vX, hL, hM, vY, vZ, v0, v1, v2, v3, v4 int64
	var v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk int64
	var wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz, d6 int64
	var wA, wB, wC, d7, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO int64
	var wP, wQ, hN, hO, wR, wS, hP, wT, wU, wV, wW, wX, wY, wZ, hQ, w0 int64
	var w1, w2, w3, w4, w5, hR, w6, w7, w8, w9, d8, xa, b0, xb, xc, xd int64
	var xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, hS int64
	var hT, xt, hU, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG int64
	var xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW int64
	var xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc int64
	var yd, hV, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr int64
	var ys, yt, yu, yv, hW, yw, hX, yx, yy, yz, yA, d9, yB, yC, yD, ea int64
	var yE, yF, hY, yG, yH, yI, yJ, yK, yL, hZ, yM, yN, yO, yP, yQ, yR int64
	var yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7 int64
	var y8, y9, za, h0 int64
	_, _, _, _, _ = kL, kN, kO, lt, lv
	aJ = 0
	f6 = float64(0)
	h1 = m.G0
	b = h1 - 16432
	m.G0 = b
	cb = 33030144
	eb = -1
	h = aJ
	i = aJ
	j = aJ
	k = aJ
	l = aJ
	n = aJ
	o = aJ
	p = aJ
	q = aJ
	r = aJ
	s = aJ
	t = aJ
	u = aJ
	O = f6
	v = aJ
	w = aJ
	x = aJ
	y = aJ
	bG = aJ
	z = aJ
	A = aJ
	B = aJ
	C = aJ
	D = aJ
	E = aJ
	F = aJ
	G = aJ
	H = aJ
	I = aJ
	J = aJ
	K = aJ
	L = aJ
	N = aJ
	P = aJ
	c = aJ
	e = aJ
	f = aJ
	g = aJ
	bH = aJ
	bI = aJ
	bN = aJ
	b1 = aJ
	b2 = aJ
	ec = aJ
	W = f6
aM:
	if eb == 1 {
		goto aN
	}
	if uint32(cb) <= uint32(b+5808) {
		goto T
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h2-(b+5808)) < 131073 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	h3 = bG & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(h3)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b2
	Fn465(m, b+5808)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		d = W
		goto a
	}
T:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	T = bG & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b2
	ol = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = om
	Fn2092(m, b+5408, b+3656, 101296, 1175832)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		d = W
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = on
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b2
	oo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = op
	Fn2092(m, b+5392, b+3640, 99960, 1175904)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		d = W
		goto a
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = oq
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = ny
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b2
	or = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = os
	Fn2092(m, b+5376, b+3624, 88680, 1175976)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		d = W
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ot
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = nz
	Q = l3 + 8
	R = b + 5768
	h8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h8 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		d = W
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	h0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h0
	m.G0 = b + 16432
	return
a:
	mO = int32(m.ExcTag)
	za = int64(m.ExcVals[0])
	m.ExcPending = 0
	if mO == 0 {
		goto aQ
	}
	m.ExcPending = 1
aR:
	return
c:
	ms = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ms != 7 {
		goto U
	}
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	if base.I32_trunc_sat_f64_u(og) != 0 {
		goto U
	}
	cI = float64(0)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cI
	gu = float64(0)
	if base.F64_gt(cI, gu)|base.F64_lt(cI, gu) != 1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	fZ = bF & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(fZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = yv
	Fn2092(m, b+3792, b+920, 88688, 1178784)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		d = bA
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = hW
	yw = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = yw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 0
	hX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = hX
	if hW != hX {
		goto aU
	}
	oi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	f0 = base.F64_gt(oi, float64(0))
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(f0)
aT:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d9
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = yB
	if 1 < uint64(d9+-1) {
		goto aW
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gw = float64(0)
	if base.F64_gt(gv, gw)|base.F64_lt(gv, gw) == 1 {
		goto V
	}
i:
	mI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if mI != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	mJ = bF & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(mJ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	Fn1983(m, 42, 72808)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		d = bA
		goto a
	}
	goto b
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 0
	fJ = base.I32_wrap_i64(cJ)
	bC = e
	dY = float64(0)
aY:
	hP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hP
	wT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if wT != hP {
		goto aZ
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(dY, n8) != 0 {
		goto X
	}
	aX = h
	aY = i
	aZ = j
	a0 = k
	a1 = l
	a2 = n
	a3 = o
	a4 = p
	a5 = q
	a6 = r
	a7 = s
	a8 = t
	a9 = u
	bz = O
	ba = v
	bb = w
	bc = x
	bd = y
	bF = bG
	be = z
	bf = A
	bg = B
	bh = C
	bi = D
	bj = E
	bk = F
	bl = G
	bm = H
	bn = I
	bo = J
	bp = K
	bq = L
	br = N
	bs = P
	bt = c
	bu = bC
	bv = f
	bw = g
	aS = U
	bx = V
	by = S
	aV = Q
	aW = R
	bA = W
	goto c
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cs
	aX = h
	aY = i
	aZ = j
	a0 = k
	a1 = l
	a2 = n
	a3 = o
	a4 = p
	a5 = q
	a6 = r
	a7 = s
	a8 = t
	a9 = u
	bz = O
	ba = v
	bb = w
	bc = x
	bd = y
	bF = bG
	be = z
	bf = A
	bg = B
	bh = C
	bi = D
	bj = E
	bk = F
	bl = G
	bm = H
	bn = I
	bo = J
	bp = K
	bq = L
	br = N
	bs = P
	bt = c
	bu = e
	bv = aP
	bw = bD
	aS = U
	bx = V
	by = S
	aV = Q
	aW = R
	bA = W
	goto c
Z:
	di = eU
	aK = i
	eV = ec
	aI = ge
aa:
	switch di {
	case 0:
		goto a0
	default:
	}
	if eV != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	aQ = bO & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	u5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = u9
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = u7
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = vc
	Fn276(m, b+4112, l1, b+1512, b+1496, b+1480, b+1464)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		d = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ve
	Fn2092(m, b+4096, b+1448, 88600, 1177992)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		d = aI
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(ak)))
	if 1 < uint64(hA+-1) {
		goto a2
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gg = float64(0)
	if base.F64_gt(gf, gg)|base.F64_lt(gf, gg) == 1 {
		goto ab
	}
j:
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = vk
	hD = *(*int64)(unsafe.Add(a, uint32(aj)))
	if 1 < uint64(hD+-1) {
		goto a3
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) == 1 {
		goto ac
	}
k:
	ld = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ld != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		d = aI
		goto a
	}
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	rc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = rd
	eA = b + 2184
	eB = 103440
	eC = 9
	gS = *(*int64)(unsafe.Add(a, uint32(eA)+8))
	if gS&-129 == 67 {
		goto a6
	}
	ch = 0
d:
	if ch != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	ri = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = rj
	eD = b + 2168
	eE = 103456
	eF = 25
	gT = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	if gT&-129 == 67 {
		goto a7
	}
	cu = 0
l:
	if cu != 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	eM = *(*int32)(unsafe.Add(a, _consts[102]))
	eN = base.I32_wrap_i64(cJ)
	bE = c
	bU = float64(0)
a8:
	gU = 1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = gU
	rk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if rk != gU {
		goto a9
	}
	nQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bU, nQ) != 0 {
		goto ae
	}
	aX = h
	aY = i
	aZ = j
	a0 = k
	a1 = l
	a2 = n
	a3 = o
	a4 = p
	a5 = q
	a6 = r
	a7 = s
	a8 = t
	a9 = u
	bz = O
	ba = v
	bb = w
	bc = x
	bd = y
	bF = bG
	be = z
	bf = A
	bg = B
	bh = C
	bi = D
	bj = E
	bk = F
	bl = G
	bm = H
	bn = I
	bo = J
	bp = K
	bq = L
	br = N
	bs = P
	bt = bE
	bu = e
	bv = f
	bw = g
	aS = U
	bx = V
	by = S
	aV = Q
	aW = R
	bA = W
	goto c
aN:
	eU = 1
	ai = h
	aj = j
	ak = k
	al = l
	aa = n
	am = o
	an = p
	ao = q
	ap = r
	aq = s
	ar = t
	as = u
	aF = O
	at = v
	ab = w
	ac = x
	au = y
	bO = bG
	av = z
	aw = A
	ad = B
	Z = C
	ax = D
	ay = E
	az = F
	ae = G
	aA = H
	aB = I
	af = J
	ag = K
	aC = L
	X = N
	Y = P
	aG = bH
	aD = bI
	aE = bN
	ah = b1
	aH = b2
	ge = W
	goto Z
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	ou = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ox
	Fn718(m, b+5360, b+3608, 101296, b+3592, 1176048, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		d = W
		goto a
	}
	S = l5 + 8
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if cJ != 72 {
		goto ba
	}
	ib = *(*int32)(unsafe.Add(a, _consts[102]))
	nA = *(*float64)(unsafe.Add(a, uint32(l5)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+base.I32_trunc_sat_f64_u(nA))))
	f7 = base.F64_convert_i32_u(ic)
	cK = 1
bb:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cK
	*(*float64)(unsafe.Add(a, uint32(l4))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	U = b + 5752
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	V = l4 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = oC
	Fn2092(m, b+5328, b+3560, 101184, 1176120)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		d = W
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if ig != 7 {
		goto bc
	}
	nC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if base.I32_trunc_sat_f64_u(nC) == 0 {
		goto a5
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = oE
	Fn2092(m, b+5712, b+3544, 101184, 1176192)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = oG
	Fn2092(m, b+5696, b+3528, 101256, 1176264)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		d = W
		goto a
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = oH
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gz
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	cQ = base.I32_trunc_sat_f64_u(nD)
	gA = gz & 4294967295
	if gA != 7 {
		goto af
	}
	if cQ != 0 {
		goto af
	}
	ij = *(*int32)(unsafe.Add(a, _consts[102]))
	dD = ij
	goto W
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = oz
	Fn1299(m, b+5344, b+3576)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		d = W
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	f7 = nB
	cK = oA
	goto bb
af:
	cc = base.I32_wrap_i64(gA)
	if cc != 33 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = oJ
	ik = 0
	il = m.G0
	aR = il - 48
	m.G0 = aR
	ed = *(*int32)(unsafe.Add(a, _consts[102]))
	nE = *(*float64)(unsafe.Add(a, uint32(b+3512)))
	cR = ed + base.I32_trunc_sat_f64_u(nE)
	im = *(*int32)(unsafe.Add(a, uint32(cR)))
	if im == ik {
		goto be
	}
	in = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if in != 0 {
		goto bf
	}
be:
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(aR)+40)) = gB
	*(*int64)(unsafe.Add(a, uint32(aR)+32)) = gB
e:
	gD = *(*int64)(unsafe.Add(a, uint32(aR)+40))
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = gD
	oK = *(*int64)(unsafe.Add(a, uint32(aR)+32))
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = oK
	ee = base.I32_wrap_i64(gD)
	if ee == 33 {
		goto bg
	}
	if ee != 6 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 4665131079630323712
ag:
	m.G0 = aR + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = oO
	ef = b + 3496
	eg = 7664
	eh = 6
	gE = *(*int64)(unsafe.Add(a, uint32(ef)+8))
	if gE&-129 == 67 {
		goto bi
	}
	cd = 0
f:
	dS = base.F64_convert_i32_s(cd)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dS
	ce = *(*int32)(unsafe.Add(a, _consts[102]))
	if base.F64_eq(dS, float64(0)) != 0 {
		dD = ce
		goto W
	}
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gF
	cV = ce + cQ
	f8 = float64(0)
	ei = -129
	ej = 67
	ek = base.I32_wrap_i64(cJ)
	aP = f
	bD = g
	dT = f8
	cs = gF
	cn = f8
bk:
	gG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = gG
	oP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if oP != gG {
		goto bl
	}
	nH = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(dT, nH) != 0 {
		goto ah
	}
	goto Y
bd:
	dS = base.F64_convert_i32_u(base.B2i32(2 < uint32(cc&-5)) & base.B2i32(cc&-129 != 67))
	goto bj
bf:
	io = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	bV = *(*int64)(unsafe.Add(a, uint32(ed+io)))
	if bV == 0 {
		gC = 0
		*(*int64)(unsafe.Add(a, uint32(aR)+40)) = gC
		*(*int64)(unsafe.Add(a, uint32(aR)+32)) = gC
		goto e
	}
	if !(18444492273895866367 < uint64(bV)) {
		*(*int64)(unsafe.Add(a, uint32(aR)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(aR)+32)) = bV
		goto e
	}
	if bV&4398046511104 != 0 {
		Fn1964(m, aR+32, bV)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(aR)+40)) = int64(uint64(bV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(aR)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bV))
	goto e
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 4665148671816368128
	goto ag
bg:
	oL = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	*(*int64)(unsafe.Add(a, uint32(aR))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(aR)+24))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = oM
	Fn1036(m, aR+32, aR)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	nF = *(*float64)(unsafe.Add(a, uint32(aR)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(nF))
	goto ag
bi:
	nG = *(*float64)(unsafe.Add(a, uint32(ef)))
	cS = base.I32_trunc_sat_f64_u(nG)
	if eg == cS {
		cd = 1
		goto f
	}
	ip = 0
	cT = *(*int32)(unsafe.Add(a, _consts[102]))
	cU = cT + cS
	iq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if iq != eh {
		goto bm
	}
	if gE == 195 {
		goto bn
	}
	ir = Fn2073(m, eg, cS, eh)
	a = m.M
	cd = ir
	goto f
bm:
	cd = ip
	goto f
bn:
	is = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	it = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[109])))
	iu = *(*int32)(unsafe.Add(a, uint32(cU+6)))
	iv = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[110])))
	cd = base.B2i32(is == it) & base.B2i32(iu == iv)
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = oV
	el = b + 3448
	em = 103440
	en = 9
	gH = *(*int64)(unsafe.Add(a, uint32(el)+8))
	if gH&-129 == 67 {
		goto bo
	}
	cf = 0
g:
	if cf != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	o0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = o1
	eo = b + 3432
	ep = 103456
	eq = 25
	gI = *(*int64)(unsafe.Add(a, uint32(eo)+8))
	if gI&-129 == 67 {
		goto bp
	}
	ct = 0
m:
	if ct != 0 {
		goto ai
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = o3
bq:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = cL
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o6
	if ek != 72 {
		goto br
	}
	if cL != 1 {
		goto n
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if base.F64_gt(co, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(co, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	b3 = bD
	bP = base.I32_trunc_sat_f64_u(co)
bs:
	if 2147483646 < uint32(bP) {
		goto ak
	}
	if base.F64_ne(co, base.F64_convert_i32_u(bP)) != 0 {
		goto ak
	}
	nL = *(*float64)(unsafe.Add(a, uint32(l5)))
	ez = base.I32_trunc_sat_f64_u(nL)
	c5 = ce + ez
	iF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(iF) <= uint32(bP) {
		goto o
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if uint32(iG) <= uint32(bP) {
		goto o
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	bW = *(*int64)(unsafe.Add(a, uint32(ce+iH+bP<<3)))
	if bW == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(bW) {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = bW
p:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gK
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pp
	if base.I32_wrap_i64(gK) != 0 {
		goto bu
	}
	gL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = base.F64_convert_i32_u(ez)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gL
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = pq
	Fn1086(m, b+5264, b+3304, bP)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		d = W
		goto a
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ps
bu:
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pu
	aN = b3
	cg = 1
q:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = py
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = pA
	Fn410(m, b+5184, l1, b+3288)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		d = W
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pC
	iN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if iN != 0 {
		goto bv
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		d = W
		goto a
	}
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = oT
	iw = Fn2087(m, b+3480, b+3464)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		d = W
		goto a
	}
	if iw != -1 {
		goto Y
	}
	goto ah
bo:
	nI = *(*float64)(unsafe.Add(a, uint32(el)))
	cW = base.I32_trunc_sat_f64_u(nI)
	if em == cW {
		cf = 1
		goto g
	}
	iy = 0
	cX = *(*int32)(unsafe.Add(a, _consts[102]))
	cY = cX + cW
	iz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if iz != en {
		goto bw
	}
	if gH == 195 {
		goto bx
	}
	iA = Fn2073(m, em, cW, en)
	a = m.M
	cf = iA
	goto g
bw:
	cf = iy
	goto g
bx:
	oW = *(*int64)(unsafe.Add(a, uint32(cY+4)))
	oX = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[119])))
	oY = *(*int64)(unsafe.Add(a, uint32(cY+5)))
	oZ = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[120])))
	cf = base.B2i32(oW == oX) & base.B2i32(oY == oZ)
	goto g
ai:
	if cK == 1 {
		ey = l4
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	ex = b + 5296
	o4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = o5
	Fn773(m, ex, b+3416)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		d = W
		goto a
	}
	ey = ex
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 1
	nK = *(*float64)(unsafe.Add(a, uint32(ey)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_sub(base.F64_add(nK, float64(-1)), dT)
	goto bq
bp:
	nJ = *(*float64)(unsafe.Add(a, uint32(eo)))
	cZ = base.I32_trunc_sat_f64_u(nJ)
	if ep == cZ {
		ct = 1
		goto m
	}
	iB = 0
	er = *(*int32)(unsafe.Add(a, _consts[102]))
	es = er + cZ
	iC = *(*int32)(unsafe.Add(a, uint32(es)))
	if iC != eq {
		c3 = iB
		goto r
	}
	if gI == 195 {
		goto bz
	}
	iD = Fn2073(m, ep, cZ, eq)
	a = m.M
	ct = iD
	goto m
r:
	ct = c3
	goto m
bz:
	c0 = es + 4
	c1 = er + 103460
	c2 = 24
bA:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	ev = base.B2i32(et == eu)
	if et != eu {
		c3 = ev
		goto r
	}
	ew = 1
	if c2 != 0 {
		c0 = c0 + ew
		c1 = c1 + ew
		c2 = c2 + -1
		goto bA
	}
	c3 = ev
	goto r
o:
	gJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = gJ
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	pj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = pm
	Fn1292(m, b+5200, b+3368, b+3352)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		d = W
		goto a
	}
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = po
	aN = bD
	cg = base.B2i32(cL == 1)
	goto q
br:
	if ek&ei != ej {
		goto n
	}
	if cL != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	pd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = pg
	Fn688(m, b+5216, b+3400, b+3384)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		d = W
		goto a
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pi
	aN = bD
	cg = 1
	goto q
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	if base.F64_gt(co, float64(0)) != 0 {
		goto bB
	}
	c4 = 0
bC:
	b3 = c4
	bP = c4
	goto bs
bB:
	c4 = -1
	goto bC
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	o7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = pa
	Fn1292(m, b+5232, b+3336, b+3320)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		d = W
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pc
	aN = b3
	cg = 1
	goto q
bt:
	if bW&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = b3
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bW)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = int64(uint64(bW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bW))
	goto p
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	pD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = pG
	Fn718(m, b+5168, b+3272, 88680, b+3256, 1176480, 1)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		d = W
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	pO = *(*int64)(unsafe.Add(a, uint32(l4)))
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = pN
	Fn246(m, b+5152, l1, b+3240, b+3224, b+3208)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		d = W
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pS
	iR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if iR != 0 {
		goto bD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		d = W
		goto a
	}
	goto b
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	pT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = pW
	Fn718(m, b+5632, b+3192, 99960, b+3176, 1176552, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		d = W
		goto a
	}
	if cc != 72 {
		goto bE
	}
	if cg == 0 {
		goto al
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if base.F64_gt(cp, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(cp, float64(4.294967296e+09)) == 0 {
		goto am
	}
	b4 = aP
	bQ = base.I32_trunc_sat_f64_u(cp)
bF:
	if 2147483646 < uint32(bQ) {
		goto an
	}
	if base.F64_ne(cp, base.F64_convert_i32_u(bQ)) != 0 {
		goto an
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if uint32(iU) <= uint32(bQ) {
		goto s
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if uint32(iV) <= uint32(bQ) {
		goto s
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	bX = *(*int64)(unsafe.Add(a, uint32(ce+iW+bQ<<3)))
	if bX == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(bX) {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = bX
t:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gN
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = qf
	if base.I32_wrap_i64(gN) != 0 {
		goto bH
	}
	gO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = gO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_convert_i32_u(cQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gO
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = qg
	Fn1086(m, b+5120, b+3064, bQ)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		d = W
		goto a
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = qi
bH:
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qk
	bB = b4
u:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gP
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ql
	if base.I32_wrap_i64(gP) != 1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	qm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(l3)))
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = qo
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = qv
	Fn55(m, b+5040, l1, b+2984, b+2968, b+2952, b+2936, b+2920)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = qx
	Fn621(m, b+5008, b+2904)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = qB
	Fn792(m, b+5024, b+2888, b+2872)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		d = W
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qD
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = qP
	Fn2092(m, b+4976, b+2856, 88688, 1176624)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		d = W
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gQ
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qQ
	if base.I32_wrap_i64(gQ) != 1 {
		goto bK
	}
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = qS
bL:
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = qV
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	nM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(nM, float64(-1))
	if base.I32_wrap_i64(gR) != 0 {
		goto bM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		d = W
		goto a
	}
	goto b
s:
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = gM
	goto t
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = qc
	Fn1292(m, b+5056, b+3128, b+3112)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		d = W
		goto a
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qe
	bB = aP
	goto u
bE:
	if base.B2i32(cc&ei == ej)&cg != 1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = p6
	Fn688(m, b+5072, b+3160, b+3144)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		d = W
		goto a
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = p8
	bB = aP
	goto u
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	if base.F64_gt(cp, float64(0)) != 0 {
		goto bN
	}
	c6 = 0
bO:
	b4 = c6
	bQ = c6
	goto bF
bN:
	c6 = -1
	goto bO
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = p0
	Fn1292(m, b+5088, b+3096, b+3080)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		d = W
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = p2
	bB = b4
	goto u
bG:
	if bX&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b4
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bX)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = int64(uint64(bX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bX))
	goto t
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	qE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qH = *(*int64)(unsafe.Add(a, uint32(l3)))
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = qG
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = qL
	Fn276(m, b+4992, l1, b+3048, b+3032, b+3016, b+3000)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		d = W
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qN
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = qU
	Fn740(m, b+4960, b+2840)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		d = W
		goto a
	}
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = qZ
	Fn718(m, b+5600, b+2824, 88688, b+2808, 1176696, 1)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		d = W
		goto a
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if base.F64_ne(f9, float64(0)) != 0 {
		goto bP
	}
	if uint32(cb) <= uint32(b+7904) {
		goto ao
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i9-(b+7904)) < 131073 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn465(m, b+7904)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		d = W
		goto a
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = q1
	Fn2092(m, b+7888, b+2792, 4208, 1110816)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = q3
	Fn2092(m, b+7872, b+2776, 88744, 1110888)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	q4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = q9
	Fn409(m, b+7856, l1, b+2760, b+2744, b+2728)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		d = W
		goto a
	}
bP:
	ga = float64(0)
	if base.F64_eq(f9, ga) != 0 {
		goto bQ
	}
	gb = ga
bR:
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = rb
	nN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gc = base.F64_add(nN, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gc
	aP = bB
	bD = aN
	dT = gc
	cs = 2
	cn = gb
	goto bk
bQ:
	gb = float64(1)
	goto bR
a6:
	nO = *(*float64)(unsafe.Add(a, uint32(eA)))
	c7 = base.I32_trunc_sat_f64_u(nO)
	if eB == c7 {
		ch = 1
		goto d
	}
	je = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[102]))
	c9 = c8 + c7
	jf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if jf != eC {
		goto bS
	}
	if gS == 195 {
		goto bT
	}
	jg = Fn2073(m, eB, c7, eC)
	a = m.M
	ch = jg
	goto d
bS:
	ch = je
	goto d
bT:
	re = *(*int64)(unsafe.Add(a, uint32(c9+4)))
	rf = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[119])))
	rg = *(*int64)(unsafe.Add(a, uint32(c9+5)))
	rh = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[120])))
	ch = base.B2i32(re == rf) & base.B2i32(rg == rh)
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = sM
	Fn2092(m, b+4560, b+2152, 89536, 1177344)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		d = W
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d1
	Fn2092(m, b+4544, b+2136, 74728, 1177416)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		d = W
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = g0
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = sN
	cv = b + 5720
	if base.I32_wrap_i64(g0) != 72 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	jN = *(*int32)(unsafe.Add(a, _consts[102]))
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+base.I32_trunc_sat_f64_u(nV))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(jO)
bV:
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = sV
	Fn2092(m, b+4512, b+2104, 88664, 1177488)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		d = W
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = g1
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = sW
	if base.I32_wrap_i64(g1) != 72 {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	eP = *(*int32)(unsafe.Add(a, _consts[102]))
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	jR = *(*int32)(unsafe.Add(a, uint32(eP+base.I32_trunc_sat_f64_u(nW))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(jR)
	dh = eP
bX:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 0
	eQ = dh + l1
	eR = b + 14192
	jU = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	jV = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	eS = b + 5560
	eT = b + 5704
	eU = 0
	ai = eS
	aj = eT
	ak = b + 5720
	al = l4 + 8
	aa = eR
	am = b + 5544
	an = b + 5528
	ao = b + 3976
	ap = b + 5480
	aq = b + 4040
	ar = eS
	as = b + 5576
	aF = base.F64_convert_i32_u(l1)
	at = b + 5432
	ab = eQ + 512
	ac = eQ + 504
	au = b + 4184
	bO = base.B2i32(uint32(eR) < uint32(cb))
	av = b + 4216
	aw = b + 4200
	ad = jU
	Z = jV
	ax = b + 4152
	ay = b + 4264
	az = b + 4280
	ae = b + 5608
	aA = b + 4440
	aB = eT
	af = b + 4472
	ag = b + 5624
	aC = b + 5656
	X = dh
	Y = cv
	aG = U
	aD = V
	aE = S
	ah = Q
	aH = R
	ge = float64(0)
	goto Z
a7:
	nP = *(*float64)(unsafe.Add(a, uint32(eD)))
	da = base.I32_trunc_sat_f64_u(nP)
	if eE == da {
		cu = 1
		goto l
	}
	jh = 0
	eG = *(*int32)(unsafe.Add(a, _consts[102]))
	eH = eG + da
	ji = *(*int32)(unsafe.Add(a, uint32(eH)))
	if ji != eF {
		de = jh
		goto v
	}
	if gT == 195 {
		goto bY
	}
	jj = Fn2073(m, eE, da, eF)
	a = m.M
	cu = jj
	goto l
v:
	cu = de
	goto l
bY:
	db = eH + 4
	dc = eG + 103460
	dd = 24
bZ:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	eK = base.B2i32(eI == eJ)
	if eI != eJ {
		de = eK
		goto v
	}
	eL = 1
	if dd != 0 {
		db = db + eL
		dc = dc + eL
		dd = dd + -1
		goto bZ
	}
	de = eK
	goto v
ae:
	if eN != 72 {
		goto b0
	}
	if base.F64_gt(bU, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(bU, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	b5 = bE
	bR = base.I32_trunc_sat_f64_u(bU)
b1:
	if 2147483646 < uint32(bR) {
		goto aq
	}
	if base.F64_ne(bU, base.F64_convert_i32_u(bR)) != 0 {
		goto aq
	}
	nR = *(*float64)(unsafe.Add(a, uint32(l5)))
	eO = base.I32_trunc_sat_f64_u(nR)
	dg = eM + eO
	jm = *(*int32)(unsafe.Add(a, uint32(dg)))
	if uint32(jm) <= uint32(bR) {
		goto w
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if uint32(jn) <= uint32(bR) {
		goto w
	}
	jo = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	bY = *(*int64)(unsafe.Add(a, uint32(eM+jo+bR<<3)))
	if bY == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(bY) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = bY
x:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gW
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = rH
	if base.I32_wrap_i64(gW) != 0 {
		goto b3
	}
	gX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = gX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(eO)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gX
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = rI
	Fn1086(m, b+4736, b+1944, bR)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		d = W
		goto a
	}
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = rK
b3:
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = rM
	aT = b5
y:
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = rQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = rS
	Fn410(m, b+4656, l1, b+1928)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		d = W
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rU
	ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if ju != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		d = W
		goto a
	}
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	rl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ro
	jk = Fn2087(m, b+2072, b+2056)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		d = W
		goto a
	}
	if jk != -1 {
		aX = h
		aY = i
		aZ = j
		a0 = k
		a1 = l
		a2 = n
		a3 = o
		a4 = p
		a5 = q
		a6 = r
		a7 = s
		a8 = t
		a9 = u
		bz = O
		ba = v
		bb = w
		bc = x
		bd = y
		bF = bG
		be = z
		bf = A
		bg = B
		bh = C
		bi = D
		bj = E
		bk = F
		bl = G
		bm = H
		bn = I
		bo = J
		bp = K
		bq = L
		br = N
		bs = P
		bt = bE
		bu = e
		bv = f
		bw = g
		aS = U
		bx = V
		by = S
		aV = Q
		aW = R
		bA = W
		goto c
	}
	goto ae
w:
	gV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = gV
	goto x
b0:
	if eN&-129 != 67 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	rv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ry
	Fn688(m, b+4688, b+2008, b+1992)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		d = W
		goto a
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = rA
	aT = bE
	goto y
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	if base.F64_gt(bU, float64(0)) != 0 {
		goto b6
	}
	df = 0
b7:
	b5 = df
	bR = df
	goto b1
b6:
	df = -1
	goto b7
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	rp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = rs
	Fn1292(m, b+4704, b+1976, b+1960)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		d = W
		goto a
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ru
	aT = b5
	goto y
b2:
	if bY&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b5
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bY)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = int64(uint64(bY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bY))
	goto x
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	rB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = rE
	Fn1292(m, b+4672, b+2040, b+2024)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		d = W
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = rG
	aT = bE
	goto y
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	rV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rY
	Fn718(m, b+4640, b+1912, 88680, b+1896, 1177056, 1)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		d = W
		goto a
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = r0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	r1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = r2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = r8
	Fn246(m, b+5584, l1, b+1880, b+1864, b+1848)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		d = W
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if jy != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		d = W
		goto a
	}
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	r9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = sc
	Fn718(m, b+4624, b+1832, 99960, b+1816, 1177128, 1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		d = W
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = se
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = sm
	Fn276(m, b+4608, l1, b+1800, b+1784, b+1768, b+1752)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = so
	Fn2092(m, b+4592, b+1736, 88688, 1177200)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		d = W
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = gY
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = sp
	if base.I32_wrap_i64(gY) != 1 {
		goto b9
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = sr
ca:
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = su
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 1
	nS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_add(nS, float64(-1))
	if base.I32_wrap_i64(gZ) != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		d = W
		goto a
	}
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = st
	Fn740(m, b+4576, b+1720)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		d = W
		goto a
	}
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = sy
	Fn718(m, b+5504, b+1704, 88688, b+1688, 1177272, 1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		d = W
		goto a
	}
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if base.F64_ne(nT, float64(0)) != 0 {
		goto cc
	}
	if uint32(cb) <= uint32(b+12096) {
		goto ar
	}
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(jG-(b+12096)) < 131073 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn465(m, b+12096)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		d = W
		goto a
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = sA
	Fn2092(m, b+12080, b+1672, 4208, 1110816)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = sC
	Fn2092(m, b+12064, b+1656, 88744, 1110888)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = sI
	Fn409(m, b+12048, l1, b+1640, b+1624, b+1608)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		d = W
		goto a
	}
cc:
	sJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = sJ
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gd = base.F64_add(nU, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l6))) = gd
	sK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = sK
	bE = aT
	bU = gd
	goto a8
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = sP
	Fn1299(m, b+4528, b+2120)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		d = W
		goto a
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = sR
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = sY
	Fn1299(m, b+4496, b+2088)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		d = W
		goto a
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = s0
	jT = *(*int32)(unsafe.Add(a, _consts[102]))
	dh = jT
	goto bX
as:
	lF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if lF != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	lG = bO & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(lG)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		d = aI
		goto a
	}
	goto b
a0:
	g2 = 1
	*(*int64)(unsafe.Add(a, uint32(aC))) = g2
	s3 = *(*int64)(unsafe.Add(a, uint32(al)))
	if s3 != g2 {
		goto ce
	}
	nX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	nY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(nX, nY) == 0 {
		goto as
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	aM = bO & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	s8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s9
	eW = b + 664
	eX = 103456
	eY = 25
	g3 = *(*int64)(unsafe.Add(a, uint32(eW)+8))
	if g3&-129 == 67 {
		goto cg
	}
	cw = 0
z:
	if cw == 0 {
		goto ch
	}
	ta = *(*int64)(unsafe.Add(a, uint32(aD)))
	if ta == 1 {
		e6 = l4
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	e5 = b + 4480
	tb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = tc
	Fn773(m, e5, b+648)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		d = aI
		goto a
	}
	e6 = e5
ci:
	*(*int64)(unsafe.Add(a, uint32(Y))) = 1
	n0 = *(*float64)(unsafe.Add(a, uint32(e6)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_sub(base.F64_add(n0, float64(-1)), aI)
cj:
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = tg
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if e7 != 72 {
		goto ck
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(ag)))
	if g4 != 1 {
		d3 = g4
		goto A
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if base.F64_gt(cq, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(cq, float64(4.294967296e+09)) == 0 {
		goto at
	}
	b6 = aK
	bS = base.I32_trunc_sat_f64_u(cq)
cl:
	if 2147483646 < uint32(bS) {
		goto au
	}
	if base.F64_ne(cq, base.F64_convert_i32_u(bS)) != 0 {
		goto au
	}
	n1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	e8 = base.I32_trunc_sat_f64_u(n1)
	dp = X + e8
	j3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if uint32(j3) <= uint32(bS) {
		goto av
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if uint32(j4) <= uint32(bS) {
		goto av
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	bZ = *(*int64)(unsafe.Add(a, uint32(X+j5+bS<<3)))
	if bZ != 0 {
		goto cm
	}
av:
	g5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = g5
B:
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ti
	j6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if j6 != 0 {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(aA))) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = base.F64_convert_i32_u(e8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = tk
	Fn1086(m, b+4448, b+536, bS)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		d = aI
		goto a
	}
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = tm
cn:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = to
	aO = b6
	cx = 0
C:
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = tK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = tM
	Fn410(m, b+4368, l1, b+520)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		d = aI
		goto a
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = tO
	kc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if kc != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		d = aI
		goto a
	}
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	jW = bO & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(jW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = s7
	jX = Fn2087(m, b+1016, b+1000)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		d = aI
		goto a
	}
	if jX != -1 {
		goto as
	}
	goto cf
cg:
	nZ = *(*float64)(unsafe.Add(a, uint32(eW)))
	dj = base.I32_trunc_sat_f64_u(nZ)
	if eX == dj {
		cw = 1
		goto z
	}
	jZ = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[102]))
	e0 = eZ + dj
	j0 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if j0 != eY {
		dn = jZ
		goto D
	}
	if g3 == 195 {
		goto cp
	}
	j1 = Fn2073(m, eX, dj, eY)
	a = m.M
	cw = j1
	goto z
D:
	cw = dn
	goto z
cp:
	dk = e0 + 4
	dl = eZ + 103460
	dm = 24
cq:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	e3 = base.B2i32(e1 == e2)
	if e1 != e2 {
		dn = e3
		goto D
	}
	e4 = 1
	if dm != 0 {
		dk = dk + e4
		dl = dl + e4
		dm = dm + -1
		goto cq
	}
	dn = e3
	goto D
ch:
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = te
	goto cj
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	tB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = tE
	Fn1292(m, b+4384, b+600, b+584)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		d = aI
		goto a
	}
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = tG
	aO = aK
	cx = base.B2i32(d3 != 1)
	goto C
ck:
	d2 = *(*int64)(unsafe.Add(a, uint32(ag)))
	if e7&-129 != 67 {
		d3 = d2
		goto A
	}
	if d2 != 1 {
		d3 = d2
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	tv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ty
	Fn688(m, b+4400, b+632, b+616)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		d = aI
		goto a
	}
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = tA
	aO = aK
	cx = 0
	goto C
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	if base.F64_gt(cq, float64(0)) != 0 {
		goto cr
	}
	do = 0
cs:
	b6 = do
	bS = do
	goto cl
cr:
	do = -1
	goto cs
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	tp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ts
	Fn1292(m, b+4416, b+568, b+552)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		d = aI
		goto a
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = tu
	aO = b6
	cx = 0
	goto C
cm:
	if !(18444492273895866367 < uint64(bZ)) {
		*(*int64)(unsafe.Add(a, uint32(af))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = bZ
		goto B
	}
	if bZ&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b6
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bZ)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(af))) = int64(uint64(bZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_convert_i32_u(base.I32_wrap_i64(bZ))
	goto B
co:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	tP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = tS
	Fn718(m, b+4352, b+504, 88680, b+488, 1177560, 1)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		d = aI
		goto a
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = tW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = tZ
	Fn246(m, b+4336, l1, b+472, b+456, b+440)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		d = aI
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = t4
	kg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if kg != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		d = aI
		goto a
	}
	goto b
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	t5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t8
	Fn718(m, b+4320, b+424, 99960, b+408, 1177632, 1)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		d = aI
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	ud = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ue
	Fn2092(m, b+4304, b+392, 101272, 1177704)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		d = aI
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = g6
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if cx|base.F64_ne(n2, float64(0)) != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ug
	Fn2092(m, b+4288, b+376, 88600, 1177776)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		d = aI
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g8
cv:
	*(*int64)(unsafe.Add(a, uint32(az))) = 7
	*(*int64)(unsafe.Add(a, uint32(ay))) = 2
	ha = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = ha
	hb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = uk
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ha
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hb
	Fn47(m, b+5472, b+360, b+344, b+328, b+312, b+296, b+280)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		d = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = us
	Fn2092(m, b+4240, b+264, 74728, 1177848)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		d = aI
		goto a
	}
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = uu
	kn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if kn != 72 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	e9 = 72
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[225]))))
	dq = Z * 12
	cy = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[226])))
	ko = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[227])))
	if uint32(ko) <= uint32(cy) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[226]))) = cy + fa
	kp = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*uint8)(unsafe.Add(a, uint32(kp+int32(uint32(cy)>>4)))) = uint8(e9)
	ci = cy
cy:
	cz = X + ci
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = ci + 16
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = uw
	fb = b + 152
	bJ = *(*float64)(unsafe.Add(a, uint32(fb)))
	hc = *(*int64)(unsafe.Add(a, uint32(fb)+8))
	hd = hc + -1
	if 3 < uint64(hd) {
		goto E
	}
	switch base.I32_wrap_i64(hd) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto cz
	}
	he = base.I64_reinterpret_f64(bJ)
	if 18444492273895866367 < uint64(he) {
		goto cA
	}
	hf = he
cB:
	cM = hf
aw:
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[102]))
	ff = ku + ci
	*(*int32)(unsafe.Add(a, uint32(ff))) = 1
	if cM == 0 {
		goto cC
	}
	hh = cM
cD:
	*(*int64)(unsafe.Add(a, uint32(ff+kt)+16)) = hh
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	fh = 72
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(fg)%32))+uint32(_consts[225]))))
	ds = ad * 12
	cA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[226])))
	kv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[227])))
	if uint32(kv) <= uint32(cA) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[226]))) = cA + fi
	kw = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*uint8)(unsafe.Add(a, uint32(kw+int32(uint32(cA)>>4)))) = uint8(fh)
	b7 = cA
cF:
	b8 = X + b7
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b7 + 16
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	hi = 3
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = hi
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = uy
	fj = b + 136
	bK = *(*float64)(unsafe.Add(a, uint32(fj)))
	hj = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	hk = hj + -1
	if uint64(hi) < uint64(hk) {
		goto F
	}
	switch base.I32_wrap_i64(hk) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto cG
	}
	hl = base.I64_reinterpret_f64(bK)
	if 18444492273895866367 < uint64(hl) {
		goto cH
	}
	hm = hl
cI:
	cN = hm
ax:
	kA = 0
	kB = *(*int32)(unsafe.Add(a, _consts[102]))
	fn = kB + b7
	*(*int32)(unsafe.Add(a, uint32(fn))) = 1
	if cN == 0 {
		goto cJ
	}
	ho = cN
cK:
	*(*int64)(unsafe.Add(a, uint32(fn+kA)+16)) = ho
	*(*int32)(unsafe.Add(a, uint32(b8))) = 2
	*(*int64)(unsafe.Add(a, uint32(b8)+24)) = -2243003720663040
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uA
	fo = b + 120
	bL = *(*float64)(unsafe.Add(a, uint32(fo)))
	hp = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	hq = hp + -1
	if 3 < uint64(hq) {
		goto G
	}
	switch base.I32_wrap_i64(hq) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto cL
	}
	hr = base.I64_reinterpret_f64(bL)
	if 18444492273895866367 < uint64(hr) {
		goto cM
	}
	hs = hr
cN:
	cO = hs
ay:
	kE = *(*int32)(unsafe.Add(a, _consts[102]))
	fs = kE + b7
	*(*int32)(unsafe.Add(a, uint32(fs))) = 3
	if cO == 0 {
		goto cO
	}
	hu = cO
cP:
	*(*int64)(unsafe.Add(a, uint32(fs+16)+16)) = hu
	*(*int32)(unsafe.Add(a, uint32(b8))) = 3
	*(*int64)(unsafe.Add(a, uint32(av))) = 1
	hv = 72
	*(*int64)(unsafe.Add(a, uint32(aw))) = hv
	*(*int64)(unsafe.Add(a, uint32(au))) = hv
	hw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = hw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = base.F64_convert_i32_u(ci)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = base.F64_convert_i32_u(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = uE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hw
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uJ
	Fn581(m, b+4224, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		d = aI
		goto a
	}
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = uL
cQ:
	kI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if kI != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		d = aI
		goto a
	}
	goto b
cu:
	*(*int64)(unsafe.Add(a, uint32(ae))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 4607182418800017408
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = uN
	Fn2092(m, b+5440, b+248, 108456, 1264608)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		d = aI
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ax))) = 1
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = uT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hx
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = uW
	Fn1921(m, b+4160, b+232, b+216, b+200, b+184, b+168)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		d = aI
		goto a
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = uY
	goto cQ
cx:
	kq = Fn1985(m, fa, e9)
	a = m.M
	ci = kq
	goto cy
E:
	cM = hc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bJ)) | -2251799813685248
	goto aw
cz:
	if base.F64_ge(bJ, float64(0)) == 0 {
		goto cS
	}
	if base.F64_lt(bJ, float64(4.294967296e+09)) != 0 {
		goto E
	}
cS:
	if base.F64_ge(bJ, float64(2.251799813685248e+15)) == 0 {
		goto az
	}
	if base.F64_lt(bJ, float64(2.251804108652544e+15)) == 0 {
		goto az
	}
	fe = base.I32_trunc_sat_f64_u(base.F64_add(bJ, float64(-2.251799813685248e+15)))
cT:
	cM = base.I64_extend_i32_u(fe) | -2212217395085312
	goto aw
cA:
	hf = 9221120237041090560
	goto cB
az:
	kr = 0
	fc = Fn1963(m, kr, 4)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, _consts[102]))
	dr = fc + ks
	hg = base.I64_trunc_sat_f64_u(base.F64_abs(bJ))
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(dr))) = base.F64_lt(bJ, float64(0))
	if uint64(hg) < 4294967296 {
		goto cU
	}
	fd = 2
cV:
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fd
	fe = fc
	goto cT
cU:
	fd = 1
	goto cV
cC:
	hh = -2243003720663040
	goto cD
cE:
	kx = Fn1985(m, fi, fh)
	a = m.M
	b7 = kx
	goto cF
F:
	cN = hj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bK)) | -2251799813685248
	goto ax
cG:
	if base.F64_ge(bK, float64(0)) == 0 {
		goto cW
	}
	if base.F64_lt(bK, float64(4.294967296e+09)) != 0 {
		goto F
	}
cW:
	if base.F64_ge(bK, float64(2.251799813685248e+15)) == 0 {
		goto aA
	}
	if base.F64_lt(bK, float64(2.251804108652544e+15)) == 0 {
		goto aA
	}
	fm = base.I32_trunc_sat_f64_u(base.F64_add(bK, float64(-2.251799813685248e+15)))
cX:
	cN = base.I64_extend_i32_u(fm) | -2212217395085312
	goto ax
cH:
	hm = 9221120237041090560
	goto cI
aA:
	ky = 0
	fk = Fn1963(m, ky, 4)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, _consts[102]))
	dt = fk + kz
	hn = base.I64_trunc_sat_f64_u(base.F64_abs(bK))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = hn
	*(*int32)(unsafe.Add(a, uint32(dt))) = base.F64_lt(bK, float64(0))
	if uint64(hn) < 4294967296 {
		goto cY
	}
	fl = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = fl
	fm = fk
	goto cX
cY:
	fl = 1
	goto cZ
cJ:
	ho = -2243003720663040
	goto cK
G:
	cO = hp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bL)) | -2251799813685248
	goto ay
cL:
	if base.F64_ge(bL, float64(0)) == 0 {
		goto c0
	}
	if base.F64_lt(bL, float64(4.294967296e+09)) != 0 {
		goto G
	}
c0:
	if base.F64_ge(bL, float64(2.251799813685248e+15)) == 0 {
		goto aB
	}
	if base.F64_lt(bL, float64(2.251804108652544e+15)) == 0 {
		goto aB
	}
	fr = base.I32_trunc_sat_f64_u(base.F64_add(bL, float64(-2.251799813685248e+15)))
c1:
	cO = base.I64_extend_i32_u(fr) | -2212217395085312
	goto ay
cM:
	hs = 9221120237041090560
	goto cN
aB:
	kC = 0
	fp = Fn1963(m, kC, 4)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, _consts[102]))
	du = fp + kD
	ht = base.I64_trunc_sat_f64_u(base.F64_abs(bL))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(du))) = base.F64_lt(bL, float64(0))
	if uint64(ht) < 4294967296 {
		goto c2
	}
	fq = 2
c3:
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = fq
	fr = fp
	goto c1
c2:
	fq = 1
	goto c3
cO:
	hu = -2243003720663040
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	uZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u2
	Fn718(m, b+4128, b+24, 89536, b+8, 1177920, 1)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		d = aI
		goto a
	}
	kL = 0
	ft = *(*int32)(unsafe.Add(a, _consts[241]))
	fu = ft + 1
	*(*int32)(unsafe.Add(a, _consts[241])) = fu
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = u4
	kM = *(*int32)(unsafe.Add(a, _consts[244]))
	if ft < kM {
		fy = fu
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	kN = 0
	fv = *(*int32)(unsafe.Add(a, _consts[241]))
	dv = *(*int32)(unsafe.Add(a, _consts[244]))
	if fv <= dv {
		fw = dv
		goto c4
	}
	dw = dv
c5:
	if dw != 0 {
		goto c6
	}
	cj = 8
c7:
	if cj < fv {
		dw = cj
		goto c5
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = cj
	fw = cj
c4:
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[245]))
	fx = Fn461(m, kP, fw*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[245])) = fx
	if fx != 0 {
		goto c8
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	kR = *(*int32)(unsafe.Add(a, _consts[245]))
	fz = kR + fy*164 + -164
	fA = b + 3676
	if fA == 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	di = 1
	aK = aO
	eV = 0
	goto aa
c8:
	kQ = *(*int32)(unsafe.Add(a, _consts[241]))
	fy = kQ
	goto aC
c6:
	cj = dw << 1
	goto c7
c9:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	di = 0
	aI = gn
	goto aa
a1:
	lv = 0
	lw = *(*int32)(unsafe.Add(a, _consts[241]))
	*(*int32)(unsafe.Add(a, _consts[241])) = lw + -1
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wv
	ww = *(*int64)(unsafe.Add(a, _consts[246]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ww
	wx = *(*int64)(unsafe.Add(a, _consts[247]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = wx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	cl = bO & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = wz
	Fn2092(m, b+3872, b+1592, 100776, 1178496)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		d = aI
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d6
	wA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = wA
	if 1 < uint64(d6+-1) {
		goto db
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	gq = float64(0)
	if base.F64_gt(gp, gq)|base.F64_lt(gp, gq) != 1 {
		goto H
	}
	dX = float64(3)
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = dX
	lB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if lB != 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		d = aI
		goto a
	}
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = vi
	Fn2092(m, b+4080, b+1416, 88624, 1178064)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		d = aI
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = hB
	goto j
a2:
	if hA == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = vg
	dx = b + 1432
	d4 = *(*int64)(unsafe.Add(a, uint32(dx)+8))
	if d4 != 1 {
		goto dd
	}
	gh = *(*float64)(unsafe.Add(a, uint32(dx)))
	gi = float64(0)
	cB = base.F64_gt(gh, gi) | base.F64_lt(gh, gi)
I:
	if cB == 0 {
		goto j
	}
	goto ab
dd:
	dU = *(*float64)(unsafe.Add(a, uint32(dx)))
	if d4&-129 == 67 {
		kU = 0
		kV = *(*int32)(unsafe.Add(a, _consts[102]))
		kW = *(*int32)(unsafe.Add(a, uint32(kV+base.I32_trunc_sat_f64_u(dU))))
		cB = base.B2i32(kW != kU)
		goto I
	}
	if d4 == 4 {
		cB = base.F64_ne(dU, float64(0))
		goto I
	}
	cB = base.B2i32(base.I32_trunc_sat_f64_u(dU) != 0)
	goto I
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = vo
	Fn2092(m, b+4064, b+1384, 88664, 1178136)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		d = aI
		goto a
	}
	vp = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = vq
	k2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if k2 != 72 {
		goto de
	}
	*(*int64)(unsafe.Add(a, uint32(as))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aF
	vr = int64(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*int64)(unsafe.Add(a, uint32(ar))) = vr
	n3 = *(*float64)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = n3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	fB = 72
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[225]))))
	dz = Z * 12
	cD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[226])))
	k3 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[227])))
	if uint32(k3) <= uint32(cD) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[226]))) = cD + fC
	k4 = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*uint8)(unsafe.Add(a, uint32(k4+int32(uint32(cD)>>4)))) = uint8(fB)
	ck = cD
dg:
	cE = X + ck
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = ck + 16
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = vt
	fD = b + 1304
	bM = *(*float64)(unsafe.Add(a, uint32(fD)))
	hE = *(*int64)(unsafe.Add(a, uint32(fD)+8))
	hF = hE + -1
	if 3 < uint64(hF) {
		goto J
	}
	switch base.I32_wrap_i64(hF) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto dh
	}
	hG = base.I64_reinterpret_f64(bM)
	if 18444492273895866367 < uint64(hG) {
		goto di
	}
	hH = hG
dj:
	cP = hH
aE:
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[102]))
	fH = k9 + ck
	*(*int32)(unsafe.Add(a, uint32(fH))) = 1
	if cP == 0 {
		goto dk
	}
	hJ = cP
dl:
	*(*int64)(unsafe.Add(a, uint32(fH+k8)+16)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cE))) = 1
	*(*int64)(unsafe.Add(a, uint32(aq))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(ck)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = vx
	Fn660(m, b+4048, b+1288, b+1272)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		d = aI
		goto a
	}
	vy = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vz
dm:
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = vO
	goto k
a3:
	if hD == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = vm
	dy = b + 1400
	d5 = *(*int64)(unsafe.Add(a, uint32(dy)+8))
	if d5 != 1 {
		goto dn
	}
	gl = *(*float64)(unsafe.Add(a, uint32(dy)))
	gm = float64(0)
	cC = base.F64_gt(gl, gm) | base.F64_lt(gl, gm)
K:
	if cC == 0 {
		goto k
	}
	goto ac
dn:
	dV = *(*float64)(unsafe.Add(a, uint32(dy)))
	if d5&-129 == 67 {
		kY = 0
		kZ = *(*int32)(unsafe.Add(a, _consts[102]))
		k0 = *(*int32)(unsafe.Add(a, uint32(kZ+base.I32_trunc_sat_f64_u(dV))))
		cC = base.B2i32(k0 != kY)
		goto K
	}
	if d5 == 4 {
		cC = base.F64_ne(dV, float64(0))
		goto K
	}
	cC = base.B2i32(base.I32_trunc_sat_f64_u(dV) != 0)
	goto K
de:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = vB
	Fn2092(m, b+4016, b+1368, 108416, 1264680)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		d = aI
		goto a
	}
	vC = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = vD
	vE = int64(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*int64)(unsafe.Add(a, uint32(at))) = vE
	n4 = *(*float64)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = n4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = vK
	Fn1291(m, b+4000, b+1352, b+1336, b+1320)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		d = aI
		goto a
	}
	vL = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vM
	goto dm
df:
	k5 = Fn1985(m, fC, fB)
	a = m.M
	ck = k5
	goto dg
J:
	cP = hE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bM)) | -2251799813685248
	goto aE
dh:
	if base.F64_ge(bM, float64(0)) == 0 {
		goto do
	}
	if base.F64_lt(bM, float64(4.294967296e+09)) != 0 {
		goto J
	}
do:
	if base.F64_ge(bM, float64(2.251799813685248e+15)) == 0 {
		goto aF
	}
	if base.F64_lt(bM, float64(2.251804108652544e+15)) == 0 {
		goto aF
	}
	fG = base.I32_trunc_sat_f64_u(base.F64_add(bM, float64(-2.251799813685248e+15)))
dp:
	cP = base.I64_extend_i32_u(fG) | -2212217395085312
	goto aE
di:
	hH = 9221120237041090560
	goto dj
aF:
	k6 = 0
	fE = Fn1963(m, k6, 4)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, _consts[102]))
	dA = fE + k7
	hI = base.I64_trunc_sat_f64_u(base.F64_abs(bM))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(dA))) = base.F64_lt(bM, float64(0))
	if uint64(hI) < 4294967296 {
		goto dq
	}
	fF = 2
dr:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = fF
	fG = fE
	goto dp
dq:
	fF = 1
	goto dr
dk:
	hJ = -2243003720663040
	goto dl
a4:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 1
	hK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = vQ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hK
	vR = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = vR
	Fn718(m, b+3984, b+1256, 73776, b+1240, 1178208, 1)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		d = aI
		goto a
	}
	vS = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = vV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = vX
	Fn2092(m, b+3952, b+1224, 89512, 1178280)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		d = aI
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	vY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = vZ
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hL
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = v1
	Fn56(m, b+3936, l1, b+1208, b+1192, b+1176)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		d = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = v3
	Fn2092(m, b+3920, b+1160, 88688, 1178352)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		d = aI
		goto a
	}
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = v5
	lj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if lj != 1 {
		goto ds
	}
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = v7
dt:
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = wb
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(an))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_add(n5, float64(-1))
	ll = *(*int32)(unsafe.Add(a, uint32(am)))
	if ll != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		d = aI
		goto a
	}
	goto b
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = v9
	Fn740(m, b+3904, b+1144)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		d = aI
		goto a
	}
	goto dt
du:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = wf
	Fn718(m, b+3888, b+1128, 88688, b+1112, 1178424, 1)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		d = aI
		goto a
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = wh
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if base.F64_ne(n6, float64(0)) != 0 {
		goto dv
	}
	if aQ == 0 {
		goto aG
	}
	lo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(lo-aa) < 131073 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn465(m, aa)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		d = aI
		goto a
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = wj
	Fn2092(m, b+14176, b+1096, 4208, 1110816)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		d = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = wl
	Fn2092(m, b+14160, b+1080, 88744, 1110888)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		d = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = wr
	Fn409(m, b+14144, l1, b+1064, b+1048, b+1032)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		d = aI
		goto a
	}
dv:
	lt = 0
	lu = *(*int32)(unsafe.Add(a, _consts[241]))
	*(*int32)(unsafe.Add(a, _consts[241])) = lu + -1
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wt
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gn = base.F64_add(n7, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gn
	goto da
H:
	dX = float64(4)
	goto aD
db:
	if d6 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = wC
	dB = b + 1576
	d7 = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	if d7 != 1 {
		goto dw
	}
	gr = *(*float64)(unsafe.Add(a, uint32(dB)))
	gs = float64(0)
	cF = base.F64_gt(gr, gs) | base.F64_lt(gr, gs)
L:
	if cF == 0 {
		goto H
	}
	dX = float64(3)
	goto aD
dw:
	dW = *(*float64)(unsafe.Add(a, uint32(dB)))
	if d7&-129 == 67 {
		ly = 0
		lz = *(*int32)(unsafe.Add(a, _consts[102]))
		lA = *(*int32)(unsafe.Add(a, uint32(lz+base.I32_trunc_sat_f64_u(dW))))
		cF = base.B2i32(lA != ly)
		goto L
	}
	if d7 == 4 {
		cF = base.F64_ne(dW, float64(0))
		goto L
	}
	cF = base.B2i32(base.I32_trunc_sat_f64_u(dW) != 0)
	goto L
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = wG
	Fn718(m, b+3856, b+1560, 73776, b+1544, 1178568, 1)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		d = aI
		goto a
	}
	wH = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = wI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = wK
	Fn1981(m, b+1528)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		d = aI
		goto a
	}
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	fI = 1
	dC = bO & fI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = wO
	Fn718(m, b+3840, b+984, 89536, b+968, 1178640, fI)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		d = aI
		goto a
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = wQ
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if lJ != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	Fn1983(m, 42, 72808)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		d = aI
		goto a
	}
	goto b
dx:
	hN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = hN
	hO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = at
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aH
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hN
	Fn718(m, b+3824, b+952, 88600, b+936, 1178712, 1)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		d = aI
		goto a
	}
	aX = ai
	aY = aK
	aZ = aj
	a0 = ak
	a1 = al
	a2 = aa
	a3 = am
	a4 = an
	a5 = ao
	a6 = ap
	a7 = aq
	a8 = ar
	a9 = as
	bz = aF
	ba = at
	bb = ab
	bc = ac
	bd = au
	bF = bO
	be = av
	bf = aw
	bg = ad
	bh = Z
	bi = ax
	bj = ay
	bk = az
	bl = ae
	bm = aA
	bn = aB
	bo = af
	bp = ag
	bq = aC
	br = X
	bs = Y
	bt = c
	bu = e
	bv = f
	bw = g
	aS = aG
	bx = aD
	by = aE
	aV = ah
	aW = aH
	bA = aI
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	wY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = wZ
	fK = b + 2680
	fL = 103440
	fM = 9
	hQ = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	if hQ&-129 == 67 {
		goto dy
	}
	cm = 0
h:
	if cm != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	w4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = w5
	fN = b + 2664
	fO = 103456
	fP = 25
	hR = *(*int64)(unsafe.Add(a, uint32(fN)+8))
	if hR&-129 == 67 {
		goto dz
	}
	cG = 0
M:
	if cG != 0 {
		goto aH
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w7
dA:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d8
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = xa
	if fJ != 72 {
		goto dB
	}
	if d8 != 1 {
		goto N
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if base.F64_gt(cr, float64(-1)) == 0 {
		goto aI
	}
	if base.F64_lt(cr, float64(4.294967296e+09)) == 0 {
		goto aI
	}
	b9 = bC
	bT = base.I32_trunc_sat_f64_u(cr)
dC:
	if 2147483646 < uint32(bT) {
		goto aJ
	}
	if base.F64_ne(cr, base.F64_convert_i32_u(bT)) != 0 {
		goto aJ
	}
	oc = *(*float64)(unsafe.Add(a, uint32(l5)))
	fY = base.I32_trunc_sat_f64_u(oc)
	dN = dD + fY
	lV = *(*int32)(unsafe.Add(a, uint32(dN)))
	if uint32(lV) <= uint32(bT) {
		goto O
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	if uint32(lW) <= uint32(bT) {
		goto O
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	b0 = *(*int64)(unsafe.Add(a, uint32(dD+lX+bT<<3)))
	if b0 == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(b0) {
		goto dD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = b0
P:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hT
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = xt
	if base.I32_wrap_i64(hT) != 0 {
		goto dE
	}
	hU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = base.F64_convert_i32_u(fY)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hU
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = xu
	Fn1086(m, b+4912, b+2536, bT)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		d = W
		goto a
	}
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = xw
dE:
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = xy
	aU = b9
Q:
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = xC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = xE
	Fn410(m, b+4832, l1, b+2520)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		d = W
		goto a
	}
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = xG
	ma = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if ma != 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		d = W
		goto a
	}
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = wX
	lM = Fn2087(m, b+2712, b+2696)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		d = W
		goto a
	}
	if lM != -1 {
		aX = h
		aY = i
		aZ = j
		a0 = k
		a1 = l
		a2 = n
		a3 = o
		a4 = p
		a5 = q
		a6 = r
		a7 = s
		a8 = t
		a9 = u
		bz = O
		ba = v
		bb = w
		bc = x
		bd = y
		bF = bG
		be = z
		bf = A
		bg = B
		bh = C
		bi = D
		bj = E
		bk = F
		bl = G
		bm = H
		bn = I
		bo = J
		bp = K
		bq = L
		br = N
		bs = P
		bt = c
		bu = bC
		bv = f
		bw = g
		aS = U
		bx = V
		by = S
		aV = Q
		aW = R
		bA = W
		goto c
	}
	goto X
dy:
	n9 = *(*float64)(unsafe.Add(a, uint32(fK)))
	dE = base.I32_trunc_sat_f64_u(n9)
	if fL == dE {
		cm = 1
		goto h
	}
	lO = 0
	dF = *(*int32)(unsafe.Add(a, _consts[102]))
	dG = dF + dE
	lP = *(*int32)(unsafe.Add(a, uint32(dG)))
	if lP != fM {
		goto dG
	}
	if hQ == 195 {
		goto dH
	}
	lQ = Fn2073(m, fL, dE, fM)
	a = m.M
	cm = lQ
	goto h
dG:
	cm = lO
	goto h
dH:
	w0 = *(*int64)(unsafe.Add(a, uint32(dG+4)))
	w1 = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[119])))
	w2 = *(*int64)(unsafe.Add(a, uint32(dG+5)))
	w3 = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[120])))
	cm = base.B2i32(w0 == w1) & base.B2i32(w2 == w3)
	goto h
aH:
	if cK == 1 {
		fX = l4
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	fW = b + 4944
	w8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = w9
	Fn773(m, fW, b+2648)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		d = W
		goto a
	}
	fX = fW
dI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 1
	ob = *(*float64)(unsafe.Add(a, uint32(fX)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_sub(base.F64_add(ob, float64(-1)), dY)
	goto dA
dz:
	oa = *(*float64)(unsafe.Add(a, uint32(fN)))
	dH = base.I32_trunc_sat_f64_u(oa)
	if fO == dH {
		cG = 1
		goto M
	}
	lR = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[102]))
	fR = fQ + dH
	lS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if lS != fP {
		dL = lR
		goto R
	}
	if hR == 195 {
		goto dJ
	}
	lT = Fn2073(m, fO, dH, fP)
	a = m.M
	cG = lT
	goto M
R:
	cG = dL
	goto M
dJ:
	dI = fR + 4
	dJ = fQ + 103460
	dK = 24
dK:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	fU = base.B2i32(fS == fT)
	if fS != fT {
		dL = fU
		goto R
	}
	fV = 1
	if dK != 0 {
		dI = dI + fV
		dJ = dJ + fV
		dK = dK + -1
		goto dK
	}
	dL = fU
	goto R
O:
	hS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = hS
	goto P
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = xq
	Fn1292(m, b+4848, b+2600, b+2584)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		d = W
		goto a
	}
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = xs
	aU = bC
	goto Q
dB:
	if fJ&-129 != 67 {
		goto N
	}
	if d8 != 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = xk
	Fn688(m, b+4864, b+2632, b+2616)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		d = W
		goto a
	}
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = xm
	aU = bC
	goto Q
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	if base.F64_gt(cr, float64(0)) != 0 {
		goto dL
	}
	dM = 0
dM:
	b9 = dM
	bT = dM
	goto dC
dL:
	dM = -1
	goto dM
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = xe
	Fn1292(m, b+4880, b+2568, b+2552)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		d = W
		goto a
	}
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = xg
	aU = b9
	goto Q
dD:
	if b0&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(b0)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = int64(uint64(b0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = base.F64_convert_i32_u(base.I32_wrap_i64(b0))
	goto P
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = xK
	Fn718(m, b+4816, b+2504, 88680, b+2488, 1176768, 1)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		d = W
		goto a
	}
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = xM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	xN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = xO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	xS = *(*int64)(unsafe.Add(a, uint32(l4)))
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = xU
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = xS
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = xR
	Fn246(m, b+5568, l1, b+2472, b+2456, b+2440)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		d = W
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if me != 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		d = W
		goto a
	}
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = xY
	Fn718(m, b+5552, b+2424, 99960, b+2408, 1176840, 1)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	xZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = x3
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = x1
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = x6
	Fn276(m, b+4800, l1, b+2392, b+2376, b+2360, b+2344)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = x8
	Fn2092(m, b+5536, b+2328, 88688, 1176912)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		d = W
		goto a
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if mj != 1 {
		goto dO
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ya
dP:
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = yd
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 1
	od = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = base.F64_add(od, float64(-1))
	if base.I32_wrap_i64(hV) != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn1983(m, 42, 72808)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		d = W
		goto a
	}
	goto b
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = yc
	Fn740(m, b+4784, b+2312)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		d = W
		goto a
	}
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = yh
	Fn718(m, b+4768, b+2296, 88688, b+2280, 1176984, 1)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		d = W
		goto a
	}
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	if base.F64_ne(oe, float64(0)) != 0 {
		goto dR
	}
	if uint32(cb) <= uint32(b+10000) {
		goto aK
	}
	mn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(mn-(b+10000)) < 131073 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	Fn465(m, b+10000)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		d = W
		goto a
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = yj
	Fn2092(m, b+9984, b+2264, 4208, 1110816)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = yl
	Fn2092(m, b+9968, b+2248, 88744, 1110888)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		d = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = R
	ym = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = yr
	Fn409(m, b+9952, l1, b+2232, b+2216, b+2200)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		d = W
		goto a
	}
dR:
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = yt
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gt = base.F64_add(of, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gt
	bC = aU
	dY = gt
	goto aY
U:
	mt = *(*int32)(unsafe.Add(a, uint32(aS)))
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	cI = base.F64_convert_i32_u(base.B2i32(mt != 7) | base.B2i32(base.I32_trunc_sat_f64_u(oh) != 0))
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(fZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = yA
	mv = Fn2087(m, b+904, b+888)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		d = bA
		goto a
	}
	f0 = base.B2i32(mv == -1)
	goto aV
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	ca = bF & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = yF
	Fn2092(m, b+3776, b+856, 88688, 1178856)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		d = bA
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hY
	yG = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = yG
	if base.I32_wrap_i64(hY) != 1 {
		goto dS
	}
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = yI
dT:
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = yL
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	oj = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.F64_add(oj, float64(1))
	if base.I32_wrap_i64(hZ) != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	Fn1983(m, 42, 72808)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		d = bA
		goto a
	}
	goto b
aW:
	if d9 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	mx = bF & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(mx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = yD
	dO = b + 872
	ea = *(*int64)(unsafe.Add(a, uint32(dO)+8))
	if ea != 1 {
		goto dV
	}
	gx = *(*float64)(unsafe.Add(a, uint32(dO)))
	gy = float64(0)
	cH = base.F64_gt(gx, gy) | base.F64_lt(gx, gy)
S:
	if cH == 0 {
		goto i
	}
	goto V
dV:
	dZ = *(*float64)(unsafe.Add(a, uint32(dO)))
	if ea&-129 == 67 {
		my = 0
		mz = *(*int32)(unsafe.Add(a, _consts[102]))
		mA = *(*int32)(unsafe.Add(a, uint32(mz+base.I32_trunc_sat_f64_u(dZ))))
		cH = base.B2i32(mA != my)
		goto S
	}
	if ea == 4 {
		cH = base.F64_ne(dZ, float64(0))
		goto S
	}
	cH = base.B2i32(base.I32_trunc_sat_f64_u(dZ) != 0)
	goto S
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = yK
	Fn740(m, b+3760, b+840)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		d = bA
		goto a
	}
	goto dT
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = yP
	Fn718(m, b+3744, b+824, 88688, b+808, 1178928, 1)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		d = bA
		goto a
	}
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = yR
	mF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if mF != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	Fn1983(m, 42, 72808)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		d = bA
		goto a
	}
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = yV
	Fn718(m, b+3728, b+792, 4208, b+776, 1179000, 1)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		d = bA
		goto a
	}
	yW = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = yX
	goto i
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	f1 = 1
	dP = bF & f1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	yY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y1
	Fn718(m, b+3712, b+760, 99960, b+744, 1179072, f1)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		d = bA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	y2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y5
	Fn718(m, b+3696, b+728, 88680, b+712, 1179144, 1)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		d = bA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aW
	y6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = y9
	Fn718(m, b+3680, b+696, 101296, b+680, 1179216, 1)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		d = bA
		goto a
	}
	goto aP
aQ:
	f2 = int32(za)
	m.G0 = b
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = b + 3676
	f5 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if f5 == 0 {
		goto aL
	}
	if f4 == 0 {
		goto aL
	}
	mP = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if mP == f4 {
		goto dX
	}
	dR = 0
dY:
	if dR != 0 {
		mQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		mR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
		mS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
		mT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
		mU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		mV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		mW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		mX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		mY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		mZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		m0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		m1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		m2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		m3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		m4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		m5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		m6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		m7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		m8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		m9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		na = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		nb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		nc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		nd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		ne = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		nf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		ng = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		nh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		ni = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		nj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		nk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		nl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		nm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		nn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		no = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		np = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		nq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
		nr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		ns = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		nt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		nu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		nv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		eb = dR
		h = nu
		i = nv
		j = nt
		k = ns
		l = nr
		n = np
		o = no
		p = nn
		q = nm
		r = nl
		s = nk
		t = nj
		u = ni
		O = ok
		v = nh
		w = ng
		x = nf
		y = ne
		bG = nq
		z = nc
		A = nd
		B = nb
		C = na
		D = m9
		E = m8
		F = m7
		G = m6
		H = m5
		I = m4
		J = m3
		K = m2
		L = m1
		N = m0
		P = mZ
		c = mY
		e = mX
		f = mW
		g = mV
		bH = mU
		bI = mT
		bN = mS
		b1 = mR
		b2 = mQ
		ec = f3
		W = d
		goto aM
	}
	Fn23(m, dQ, f3)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	dR = f5
	goto dY
}
