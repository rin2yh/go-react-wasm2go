package p6

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p5"
	"unsafe"
)

func Fn31(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var i6, b, i7, i8, i9, ja, jb, aL, aM, aN, jc, jd, je, jf, jg, cx int32
	var jh, ji, jj, jk, jl, jm, jn, G, jo, jp, jq, jr, js, jt, H, ju int32
	var jv, aO, cy, jw, jx, jy, cz, cA, cB, aP, I, jz, jA, jB, J, K int32
	var jC, jD, jE, jF, cC, cD, cE, aQ, L, jG, jH, jI, N, O, jJ, jK int32
	var jL, jM, jN, cF, jO, cG, jP, jQ, jR, cH, cI, cJ, aR, P, jS, jT int32
	var jU, v, Q, cK, jV, cL, jW, aS, cM, cN, jX, jY, cO, jZ, j0, j1 int32
	var aT, cP, j2, j3, j4, cQ, cR, cS, aU, R, j5, j6, j7, w, S, cT int32
	var j8, cU, j9, aV, cV, cW, ka, kb, cX, kc, kd, ke, kf, cY, cZ, c0 int32
	var aW, T, kg, kh, ki, x, U, c1, kj, c2, kk, aX, c3, c4, kl, km int32
	var c5, kn, ko, kp, kq, kr, ks, kt, ku, kv, c6, kw, kx, ky, c7, c8 int32
	var c9, aY, V, kz, kA, kB, W, X, kC, kD, kE, kF, kG, kH, aZ, kI int32
	var kJ, kK, Y, kL, kM, da, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int32
	var db, dc, kX, kY, kZ, dd, k0, k1, k2, de, df, dg, a0, Z, k3, k4 int32
	var k5, y, aa, dh, k6, di, k7, a1, dj, dk, k8, k9, dl, la, lb, lc int32
	var ld, le, lf, a2, lg, lh, li, ab, lj, lk, ll, lm, ln, dm, lo, lp int32
	var lq, dn, do, dp, a3, ac, lr, ls, lt, z, ad, dq, lu, dr, lv, a4 int32
	var ds, dt, lw, lx, du, ly, lz, lA, lB, a5, a6, a7, e, r, a8, a9 int32
	var lC, lD, lE, ae, lF, ba, lG, lH, lI, af, dv, s, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l9, ma, mb int32
	var mc, md, bb, me, mf, mg, ag, mh, mi, mj, mk, ml, mm, mn, mo, mp int32
	var dw, dx, dy, bc, ah, mq, mr, ms, A, ai, dz, mt, dA, mu, bd, dB int32
	var dC, mv, mw, dD, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, dE int32
	var dF, dG, be, aj, mI, mJ, mK, B, ak, dH, mL, dI, mM, bf, dJ, dK int32
	var mN, mO, dL, mP, mQ, mR, mS, bg, bh, bi, mT, mU, mV, mW, mX, mY int32
	var mZ, bj, m0, m1, m2, dM, m3, dN, dO, m4, m5, bk, m6, m7, m8, al int32
	var m9, na, nb, dP, nc, bl, nd, ne, nf, am, ng, nh, ni, bm, nj, nk int32
	var nl, an, nm, nn, no, bn, np, nq, nr, ao, ns, nt, nu, nv, dQ, dR int32
	var dS, bo, ap, nw, nx, ny, C, aq, dT, nz, dU, nA, bp, dV, dW, nB int32
	var nC, dX, nD, nE, nF, nG, nH, nI, dY, nJ, nK, nL, nM, nN, dZ, nO int32
	var nP, nQ, bq, nR, nS, nT, ar, nU, d0, d1, d2, br, as, nV, nW, nX int32
	var D, at, d3, nY, d4, nZ, bs, d5, d6, n0, n1, d7, n2, n3, n4, n5 int32
	var n6, n7, n8, d8, d9, ea, bt, au, n9, oa, ob, E, av, eb, oc, ec int32
	var od, bu, ed, ee, oe, of, ef, og, oh, oi, oj, bv, bw, bx, ok, ol int32
	var eg, om, on, oo, eh, ei, ej, by, aw, op, oq, or, F, ax, ek, os int32
	var el, ot, bz, em, en, ou, ov, eo, ow, ox, oy, oz, bA, bB, bC int32
	var c, oA, oB, ep, oC, eq, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM int64
	var oN, oO, oP, oQ, oR, oS, oT, oU, er, es, oV, oW, oX, oY, et, eu int64
	var oZ, o0, o1, o2, o3, o4, ev, o5, o6, o7, ew, o8, o9, pa, pb, pc int64
	var pd, pe, pf, ex, pg, ph, pi, pj, bD, pk, pl, pm, bE, pn, po, pp int64
	var pq, pr, ps, ey, ez, ay, eA, pt, pu, bF, pv, pw, px, py, bG, pz int64
	var pA, pB, pC, eB, eC, eD, eE, pD, pE, eF, pF, pG, pH, pI, pJ, pK int64
	var pL, pM, pN, pO, pP, eG, eH, eI, eJ, pQ, pR, eK, pS, pT, pU, pV int64
	var pW, pX, pY, pZ, p0, p1, p2, eL, eM, eN, eO, p3, p4, p5, p6, p7 int64
	var p8, p9, qa, eP, eQ, eR, eS, qb, qc, qd, qe, eT, qf, qg, qh, qi int64
	var bH, bI, eU, eV, qj, qk, ql, qm, eW, eX, eY, eZ, e0, e1, e2, az int64
	var e3, e4, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA int64
	var qB, e5, e6, qC, qD, qE, qF, qG, qH, qI, qJ, e7, e8, e9, fa, fb int64
	var aA, fc, fd, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, fe, ff int64
	var fg, fh, qV, qW, qX, qY, fi, fj, fk, fl, fm, fn, fo, aB, fp, fq int64
	var qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, fr, fs, ft, fu, ra int64
	var rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, fv, fw, rm, rn, ro int64
	var rp, rq, rr, rs, rt, ru, rv, fx, fy, fz, fA, rw, rx, ry, rz, rA int64
	var rB, rC, rD, rE, rF, bJ, bK, fB, fC, rG, rH, rI, rJ, fD, rK, rL int64
	var rM, rN, rO, rP, rQ, rR, rS, rT, rU, bL, bM, fE, fF, rV, rW, rX int64
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, fG, fH, bN, r9, sa int64
	var sb, bO, sc, sd, fI, se, sf, sg, sh, fJ, si, sj, sk, sl, fK, sm int64
	var sn, so, sp, sq, sr, fL, ss, st, su, sv, sw, sx, sy, sz, sA, sB int64
	var fM, fN, sC, sD, sE, sF, sG, sH, fO, sI, sJ, sK, sL, sM, sN, sO int64
	var fP, sP, fQ, fR, bP, bQ, sQ, sR, sS, sT, sU, sV, sW, sX, fS, fT int64
	var fU, fV, fW, aC, fX, fY, sY, sZ, s0, s1, s2, s3, s4, fZ, f0, f1 int64
	var f2, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, f3, f4, th int64
	var ti, f5, f6, tj, tk, tl, tm, tn, bR, to, tp, bS, tq, tr, ts, tt int64
	var tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ int64
	var tK, tL, f7, f8, f9, ga, tM, tN, tO, tP, gb, gc, gd, ge, gf, gg int64
	var gh, aD, gi, gj, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, gk int64
	var gl, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf int64
	var ug, bT, uh, ui, uj, uk, gm, ul, um, bU, gn, un, uo, up, uq, ur int64
	var us, ut, uu, uv, uw, ux, gp, uy, uz, uA, uB, uC, uD, uE, uF, bV int64
	var uG, uH, uI, bW, uJ, uK, uL, uM, gq, uN, uO, uP, uQ, uR, uS, gr int64
	var uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, gs, u7 int64
	var gt, gu, bX, bY, u8, u9, va, vb, vc, vd, ve, vf, gv, gw, gx, gy int64
	var gz, aE, gA, gB, vg, vh, vi, vj, vk, vl, vm, gC, gD, vn, vo, vp int64
	var vq, vr, vs, vt, vu, vv, vw, vx, vy, gE, gF, vz, vA, gG, gH, vB int64
	var vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, gI int64
	var gJ, gK, gL, vR, vS, gM, gN, gO, gP, gQ, gR, gS, aF, gT, gU, vT int64
	var vU, vV, vW, vX, vY, vZ, v0, v1, gV, gW, gX, gY, v2, v3, v4, v5 int64
	var v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl int64
	var wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, gZ, ww, wx, bZ, wy, wz int64
	var wA, b0, wB, wC, wD, wE, g0, g1, wF, wG, wH, wI, b1, g2, wJ, wK int64
	var wL, wM, b2, wN, wO, wP, b3, wQ, wR, g3, wS, wT, wU, wV, wW, wX int64
	var g4, wY, wZ, w0, w1, w2, w3, b4, w4, w5, w6, b5, w7, w8, w9, xa int64
	var xb, xc, g5, g6, aG, g7, xd, xe, b6, xf, xg, xh, xi, b7, b8, g8 int64
	var g9, xj, xk, xl, xm, ha, hb, hc, hd, he, hf, hg, aH, hh, hi, xn int64
	var xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, hj, hk, xy, xz, xA, xB int64
	var xC, xD, xE, xF, b9, hl, xG, xH, hm, xI, xJ, xK, xL, xM, hn, ho int64
	var xN, xO, xP, xQ, t, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1 int64
	var x2, hp, hq, ca, x3, x4, x5, cb, hr, hs, ht, hu, hv, hw, hx, aI int64
	var hy, u, hz, hA, hB, x6, hC, hD, d, x7, x8, x9, ya, yb, yc, cc int64
	var cd, hE, hF, yd, ye, yf, yg, hG, hH, hI, hJ, hK, hL, hM, aJ, hN int64
	var hO, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, hP, hQ, hR, hS int64
	var ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH int64
	var yI, yJ, ce, cf, hT, hU, yK, yL, yM, yN, hV, hW, hX, hY, hZ, h0 int64
	var h1, aK, h2, h3, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, cg int64
	var ch, h4, h5, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9, za, zb int64
	var zc int64
	var zd, ze, zf, zg, h6, zh, h7, zi, h8, h9, ia, ib, ic, ci, id, ie float64
	var ig, ih, cj, zj, zk, zl, f, zm, g, h, zn, ii, ij, ik, il, ck float64
	var zo, zp, im, zq, zr, in, io, ip, zs, i, iq, ir, is, it, cl, zt float64
	var j, zu, cm, cn, iu, iv, iw, co, ix, iy, iz, iA, cp, cq, zv, zw float64
	var zx, iB, iC, iD, iE, cr, iF, zy, k, zz, l, zA, iG, zB, zC, iH float64
	var iI, iJ, iK, cs, zD, iL, iM, iN, iO, iP, ct, zE, iQ, zF, iR, iS float64
	var iT, iU, iV, cu, iW, iX, iY, iZ, cv, zG, n, zH, i0, zI, i1, i2 float64
	var i3, i4, i5, cw, o, zJ, p, zK, zL, q, zM float64
	i6 = m.G0
	b = i6 - 7760
	m.G0 = b
	if 33030144 <= uint32(b+5696) {
		goto N
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(i7-(b+5696)) < 131073 {
		goto N
	}
	Fn390(m, b+5696)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
N:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	oA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = oB
	Fn1867(m, b+5664, b+4496, 82840, 1093656)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ep
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oC
	eq = ep & 4294967295
	if eq != 7 {
		goto O
	}
	zd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if base.I32_trunc_sat_f64_u(zd) != 0 {
		goto O
	}
	oD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oK
	Fn353(m, b+7744, l2, b+80, b+64, b+48, b+32)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = oM
	jb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jb == 0 {
		goto aJ
	}
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oQ
	aL = b + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM < 6 {
		goto P
	}
	if aM&2147483519 == 67 {
		goto P
	}
	ze = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(aM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ze) != 0) != 0 {
		aN = aL
		goto aK
	}
P:
	aN = b
aK:
	oR = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oS
b:
	m.G0 = b + 7760
	return
a:
	return
O:
	jc = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if jc == 0 {
		goto aL
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = er
	es = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = es
	oV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = es
	Fn529(m, b+7744, b+4480, 82840, b+4464, 1095312, 1)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = oY
	if eq == 0 {
		goto aM
	}
	et = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = et
	eu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = eu
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = eu
	Fn529(m, b+7744, b+4448, 82856, b+4432, 1095384, 1)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o4
	Fn1867(m, b+7744, b+4416, 68192, 1095456)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ev
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o5
	if ev != 1 {
		goto Q
	}
	zf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if base.F64_ne(zf, float64(4)) != 0 {
		goto Q
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = o7
	Fn1867(m, b+5632, b+4400, 83040, 1095528)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ew
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o8
	if base.I32_wrap_i64(ew) == 7 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
aO:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = pa
	Fn1867(m, b+5616, b+4384, 83048, 1095600)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ji != 1 {
		goto aP
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pc
aQ:
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = pf
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	zh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(zh, float64(-1))
	if base.I32_wrap_i64(ex) == 0 {
		goto aR
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = pj
	Fn529(m, b+5568, b+4352, 83048, b+4336, 1095672, 1)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	h7 = float64(0)
	zi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_eq(zi, h7) != 0 {
		goto aS
	}
	h8 = h7
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h8
aU:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bD
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = pk
	if 1 < uint64(bD+-1) {
		goto aV
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ia = float64(0)
	if base.F64_gt(h9, ia)|base.F64_lt(h9, ia) == 1 {
		goto R
	}
d:
	pr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ps
	Fn1867(m, b+7744, b+4272, 80136, 1110864)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ey
	Fn1867(m, b+7744, b+4256, 84056, 1110936)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ay
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ay
	if 1 < uint64(ay+-1) {
		goto aW
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	ie = float64(0)
	if base.F64_gt(id, ie)|base.F64_lt(id, ie) != 1 {
		goto e
	}
f:
	rZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = r6
	Fn353(m, b+7744, l2, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = r8
	Fn1867(m, b+7744, b+3104, 80136, 1111512)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fG
	Fn1867(m, b+7744, b+3088, 84056, 1111584)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bN
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = r9
	if 1 < uint64(bN+-1) {
		goto aX
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	ij = float64(0)
	if base.F64_gt(ii, ij)|base.F64_lt(ii, ij) == 1 {
		goto S
	}
T:
	ok = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ok != 72 {
		goto aY
	}
	ol = 0
	eg = *(*int32)(unsafe.Add(a, _consts[71]))
	zL = *(*float64)(unsafe.Add(a, uint32(l6)))
	om = *(*int32)(unsafe.Add(a, uint32(eg+base.I32_trunc_sat_f64_u(zL))+12))
	if om == ol {
		goto aZ
	}
	yG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = yJ
	Fn1867(m, b+7744, b+2992, 68168, 1111656)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ce
	hT = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hT
	hU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ce
	yK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	yL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = yL
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = yK
	Fn1159(m, b+7744, b+2976, b+2960, b+2944)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = yN
a0:
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = yU
a1:
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = y4
a2:
	oz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if oz == 0 {
		goto a3
	}
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = y8
	bA = b + 2880
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if bB < 6 {
		goto U
	}
	if bB&2147483519 == 67 {
		goto U
	}
	zM = *(*float64)(unsafe.Add(a, uint32(bA)))
	if base.B2i32(bB != 7)|base.B2i32(base.I32_trunc_sat_f64_u(zM) != 0) != 0 {
		bC = bA
		goto a4
	}
U:
	bC = b + 2864
a4:
	y9 = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = za
	goto b
aJ:
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oU
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cm
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2064)))
	iG = *(*float64)(unsafe.Add(a, uint32(r)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(bj)
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = wf
	Fn1867(m, b+7744, b+2000, 82376, 1113816)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wh
	if bj&127 != 67 {
		goto a5
	}
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if wi&4294967167 != 67 {
		goto g
	}
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = wm
	Fn1843(m, b+7744, b+1952, b+1936)
	a = m.M
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wo
V:
	zC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(r)+2056)) = zC
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(r)+2064)) = uint8(gZ)
	if uint32(base.I32_wrap_i64(gZ)) < 3 {
		goto h
	}
	m2 = 0
	dM = *(*int32)(unsafe.Add(a, _consts[74]))
	if dM == m2 {
		goto h
	}
	if uint32(l2) < uint32(dM) {
		goto a6
	}
	m3 = *(*int32)(unsafe.Add(a, _consts[75]))
	dN = int32(uint32(l2) >> 5)
	dO = m3 + dN&134217472 + dN&224
	ww = *(*int64)(unsafe.Add(a, uint32(dO)))
	wx = *(*int64)(unsafe.Add(a, uint32(dO)+16))
	if ww&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l2)>>4)))%64))&(wx^-1) == 0 {
		goto h
	}
a6:
	m4 = *(*int32)(unsafe.Add(a, _consts[76]))
	m5 = 1
	*(*uint8)(unsafe.Add(a, uint32(m4+int32(uint32(l2)>>9)))) = uint8(m5)
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bZ
	wy = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = wy
	if 1 < uint64(bZ+-1) {
		goto a7
	}
	iH = *(*float64)(unsafe.Add(a, uint32(l8)))
	iI = float64(0)
	if base.F64_gt(iH, iI)|base.F64_lt(iH, iI) == 1 {
		goto W
	}
i:
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = wI
	Fn1867(m, b+7744, b+1856, 83040, 1113960)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = b1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = g2
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(l7))) = g2
	if base.I32_wrap_i64(b1) == 7 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 4607182418800017408
a9:
	wJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = wM
	Fn25(m, b+5664, b+1840, b+1824)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
ba:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b2
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wN
	if 1 < uint64(b2+-1) {
		goto bb
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	iN = float64(0)
	if base.F64_gt(iM, iN)|base.F64_lt(iM, iN) == 1 {
		goto X
	}
j:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b4
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = w4
	if 1 < uint64(b4+-1) {
		goto bc
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	iT = float64(0)
	if base.F64_gt(iS, iT)|base.F64_lt(iS, iT) == 1 {
		goto Y
	}
k:
	xb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = xc
	Fn1867(m, b+7744, b+1680, 80136, 1114176)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g5
	Fn1867(m, b+7744, b+1664, 84056, 1114248)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aG
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aG
	if 1 < uint64(aG+-1) {
		goto bd
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	iX = float64(0)
	if base.F64_gt(iW, iX)|base.F64_lt(iW, iX) != 1 {
		goto l
	}
m:
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = xF
	Fn1867(m, b+7744, b+1456, 83744, 1114392)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = b9
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hl
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l7))) = hl
	if base.I32_wrap_i64(b9) != 72 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 1
	zH = *(*float64)(unsafe.Add(a, uint32(l7)))
	nH = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(zH))))
	i0 = base.F64_convert_i32_u(nH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = i0
	dY = 0
	i1 = i0
bf:
	if dY != 0 {
		goto Z
	}
	if base.F64_ne(i1, float64(1)) != 0 {
		goto Z
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xM
	hn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = hn
	ho = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ho
	xN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = xO
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ho
	Fn1160(m, b+7744, b+1424, b+1408)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = xQ
	nK = 0
	nL = *(*int32)(unsafe.Add(a, _consts[79]))
	nM = Fn1738(m, nK, 6)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, _consts[71]))
	dZ = nM + nN
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(dZ))) = nL + 295
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = t
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = x0
	Fn31(m, b+7744, b+1392, l2, b+1376, b+1360, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	x1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = x2
	Fn1867(m, b+7744, b+1280, 80136, 1114464)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hp
	Fn1867(m, b+7744, b+1264, 84056, 1114536)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ca
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = x3
	if 1 < uint64(ca+-1) {
		goto bg
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	i3 = float64(0)
	if base.F64_gt(i2, i3)|base.F64_lt(i2, i3) == 1 {
		goto aa
	}
ab:
	n5 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if n5 != 72 {
		goto bh
	}
	zJ = *(*float64)(unsafe.Add(a, uint32(l6)))
	n6 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(zJ))+12))
	if n6 == 0 {
		goto bi
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = yc
	Fn1867(m, b+7744, b+1168, 68168, 1114608)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cc
	hE = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = hE
	hF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cc
	yd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ye = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ye
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = yd
	Fn1159(m, b+7744, b+1152, b+1136, b+1120)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = yg
bj:
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = yn
bk:
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yx
bl:
	oj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if oj == 0 {
		goto bm
	}
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = yB
	bv = b + 1056
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if bw < 6 {
		goto ac
	}
	if bw&2147483519 == 67 {
		goto ac
	}
	zK = *(*float64)(unsafe.Add(a, uint32(bv)))
	if base.B2i32(bw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(zK) != 0) != 0 {
		bx = bv
		goto bn
	}
ac:
	bx = b + 1040
bn:
	yC = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yD
	goto b
bo:
	Fn1758(m, 42, 67216)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn1758(m, 42, 67216)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn1758(m, 42, 67216)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn1758(m, 42, 67216)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn1758(m, 42, 67216)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn1758(m, 42, 67216)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn1758(m, 42, 67216)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = sd
	Fn1867(m, b+7744, b+2848, 68192, 1111728)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fI
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = se
	if fI != 1 {
		goto bs
	}
	zo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if base.F64_eq(zo, float64(1)) != 0 {
		goto bt
	}
bs:
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = sg
	Fn1867(m, b+7744, b+864, 68192, 1111800)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sh
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	zp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	da = base.B2i32(fJ == 1) & base.F64_eq(zp, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(da)
	if da != 1 {
		goto bu
	}
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = sl
	Fn1867(m, b+7744, b+848, 82888, 1111872)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fK
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sm
	if base.I32_wrap_i64(fK) != 1 {
		goto bv
	}
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = so
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	im = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(im, float64(1))
	sr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sr
	fL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = fL
	if base.I32_wrap_i64(fL) == 0 {
		goto br
	}
	ss = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = sv
	Fn529(m, b+7744, b+816, 82888, b+800, 1111944, 1)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = sx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = im
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if kQ == 0 {
		goto bq
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = sB
	Fn529(m, b+7744, b+784, 83904, b+768, 1112016, 1)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fM
bu:
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = sD
	Fn1867(m, b+5600, b+752, 83744, 1112088)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if kT != 72 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	kU = *(*int32)(unsafe.Add(a, _consts[71]))
	zq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	kV = *(*int32)(unsafe.Add(a, uint32(kU+base.I32_trunc_sat_f64_u(zq))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(kV)
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	fO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fO
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if sI != fO {
		goto bz
	}
	zr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 2
	in = float64(0)
	db = base.F64_gt(zr, in)
	if db != 0 {
		goto bA
	}
	io = in
bB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = io
	if db != 0 {
		goto ad
	}
ae:
	td = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = tg
	Fn1867(m, b+7744, b+496, 80136, 1112736)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f3
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ti
	Fn1867(m, b+7744, b+480, 83904, 1112808)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = f6
	tj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f5
	Fn47(m, b+7744, l2, b+464, b+448, b+432)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tn
	bR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bR
	if 1 < uint64(bR+-1) {
		goto bC
	}
	iq = *(*float64)(unsafe.Add(a, uint32(l8)))
	ir = float64(0)
	if base.F64_gt(iq, ir)|base.F64_lt(iq, ir) == 1 {
		goto af
	}
n:
	tA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tH
	Fn353(m, b+7744, l2, b+352, b+336, b+320, b+304)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if lm != 72 {
		goto bD
	}
	ln = 0
	dm = *(*int32)(unsafe.Add(a, _consts[71]))
	zt = *(*float64)(unsafe.Add(a, uint32(l6)))
	lo = *(*int32)(unsafe.Add(a, uint32(dm+base.I32_trunc_sat_f64_u(zt))+12))
	if lo == ln {
		goto bE
	}
	tI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tL
	Fn1867(m, b+5424, b+224, 68168, 1112952)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = f8
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = f9
	ga = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f7
	tM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	tN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tM
	Fn1159(m, b+7744, b+208, b+192, b+176)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = tP
bF:
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = tW
bG:
	lB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lB == 0 {
		goto bH
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ua
	a5 = b + 112
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if a6 < 6 {
		goto ag
	}
	if a6&2147483519 == 67 {
		goto ag
	}
	zu = *(*float64)(unsafe.Add(a, uint32(a5)))
	if base.B2i32(a6 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(zu) != 0) != 0 {
		a7 = a5
		goto bI
	}
ag:
	a7 = b + 96
bI:
	ub = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = uc
	goto b
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	zg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	cx = base.I32_trunc_sat_f64_u(zg)
	if cx != 0 {
		goto bJ
	}
	h6 = float64(0)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h6
	if cx == 0 {
		goto aU
	}
	goto aO
bJ:
	h6 = float64(1)
	goto bK
aP:
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = pe
	Fn477(m, b+7744, b+4368)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto aQ
aS:
	h8 = float64(1)
	goto aT
R:
	pn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = pq
	Fn26(m, b+7744, l2, b+4304, b+4288)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto d
aV:
	if bD == 0 {
		goto d
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = pm
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if bE != 1 {
		goto bL
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	ic = float64(0)
	G = base.F64_gt(ib, ic) | base.F64_lt(ib, ic)
o:
	if G == 0 {
		goto d
	}
	goto R
bL:
	ci = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if bE&-129 == 67 {
		jl = 0
		jm = *(*int32)(unsafe.Add(a, _consts[71]))
		jn = *(*int32)(unsafe.Add(a, uint32(jm+base.I32_trunc_sat_f64_u(ci))))
		G = base.B2i32(jn != jl)
		goto o
	}
	if bE == 4 {
		G = base.F64_ne(ci, float64(0))
		goto o
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(ci) != 0)
	goto o
e:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = pw
	Fn1867(m, b+5584, b+4224, 84080, 1111008)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = py
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if bG != 72 {
		goto bM
	}
	jv = 0
	aO = *(*int32)(unsafe.Add(a, _consts[71]))
	zj = *(*float64)(unsafe.Add(a, uint32(l6)))
	cy = aO + base.I32_trunc_sat_f64_u(zj)
	jw = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if jw == jv {
		goto bN
	}
	pz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = pC
	Fn1867(m, b+5520, b+4080, 68168, 1111080)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	eB = 4680515446326165504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = eB
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eE
	pD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	pE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = pD
	Fn1159(m, b+5552, b+4064, b+4048, b+4032)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
bO:
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = pL
	jD = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if jD == 0 {
		goto bP
	}
	pM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = pP
	Fn1867(m, b+5504, b+3984, 68168, 1111152)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	eG = 4680516545837793280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = eG
	eH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = eJ
	pQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	pR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = pQ
	Fn1159(m, b+5536, b+3968, b+3952, b+3936)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
bQ:
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = pY
bR:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if eT != 0 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 0
ah:
	if bG != 72 {
		goto bT
	}
	kv = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[71]))
	zn = *(*float64)(unsafe.Add(a, uint32(l6)))
	kw = *(*int32)(unsafe.Add(a, uint32(c6+base.I32_trunc_sat_f64_u(zn))+12))
	if kw == kv {
		goto bU
	}
	rC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = rF
	Fn1867(m, b+7744, b+3264, 68168, 1111440)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bJ
	fB = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = fB
	fC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bJ
	rG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = rG
	Fn1159(m, b+7744, b+3248, b+3232, b+3216)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = rJ
bV:
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rQ
	goto f
aW:
	if ay == 0 {
		goto e
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = pu
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if bF != 1 {
		goto bW
	}
	ig = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	ih = float64(0)
	H = base.F64_gt(ig, ih) | base.F64_lt(ig, ih)
p:
	if H != 0 {
		goto f
	}
	goto e
bW:
	cj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if bF&-129 == 67 {
		jr = 0
		js = *(*int32)(unsafe.Add(a, _consts[71]))
		jt = *(*int32)(unsafe.Add(a, uint32(js+base.I32_trunc_sat_f64_u(cj))))
		H = base.B2i32(jt != jr)
		goto p
	}
	if bF == 4 {
		H = base.F64_ne(cj, float64(0))
		goto p
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(cj) != 0)
	goto p
bM:
	pZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = p2
	Fn1867(m, b+5488, b+4208, 68168, 1260192)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = eM
	eN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = eN
	eO = 4680515446326165504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = eL
	p3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	p4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = p4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = p3
	Fn1159(m, b+7744, b+4192, b+4176, b+4160)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = qa
	Fn1867(m, b+5472, b+4144, 68168, 1260264)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eQ
	eR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = eR
	eS = 4680516545837793280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = eP
	qb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = qb
	Fn1159(m, b+7744, b+4128, b+4112, b+4096)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = qe
	goto bR
bN:
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	cA = 72
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[127]))))
	aP = cz * 12
	I = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128])))
	jz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[129])))
	if uint32(jz) <= uint32(I) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128]))) = I + cB
	jA = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(jA+int32(uint32(I)>>4)))) = uint8(cA)
	J = I
bY:
	K = aO + J
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = -536561674270592
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	eF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = eF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = base.F64_convert_i32_u(J)
	pF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	pG = *(*int64)(unsafe.Add(a, uint32(l6)))
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = pF
	Fn804(m, b+7744, b+4016, b+4000)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = pJ
	goto bO
bX:
	jB = Fn1760(m, cB, cA)
	a = m.M
	J = jB
	goto bY
bP:
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	cD = 72
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[127]))))
	aQ = cC * 12
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[128])))
	jG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	if uint32(jG) <= uint32(L) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[128]))) = L + cE
	jH = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(jH+int32(uint32(L)>>4)))) = uint8(cD)
	N = L
b0:
	O = aO + N
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = -536561674270576
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	eK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = eK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_convert_i32_u(N)
	pS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	pT = *(*int64)(unsafe.Add(a, uint32(l6)))
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = pS
	Fn804(m, b+7744, b+3920, b+3904)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pW
	goto bQ
bZ:
	jI = Fn1760(m, cE, cD)
	a = m.M
	N = jI
	goto b0
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	zk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	cF = base.B2i32(eT != 7) | base.B2i32(base.I32_trunc_sat_f64_u(zk) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(cF)
	if cF != 1 {
		goto ah
	}
	if bG != 72 {
		goto b1
	}
	jO = 0
	cG = *(*int32)(unsafe.Add(a, _consts[71]))
	zl = *(*float64)(unsafe.Add(a, uint32(l6)))
	jP = *(*int32)(unsafe.Add(a, uint32(cG+base.I32_trunc_sat_f64_u(zl))+12))
	if jP == jO {
		goto b2
	}
	qf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = qi
	Fn1867(m, b+7744, b+3680, 68168, 1111224)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bH
	eU = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = eU
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bH
	qj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = qj
	Fn1159(m, b+7744, b+3664, b+3648, b+3632)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qm
b3:
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = qv
	Fn252(m, b+7744, l2, b+3568)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qx
	j1 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[71]))
	zm = *(*float64)(unsafe.Add(a, uint32(l6)))
	cP = aT + base.I32_trunc_sat_f64_u(zm)
	j2 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if j2 == j1 {
		goto b4
	}
	qy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = qB
	Fn1867(m, b+5456, b+3552, 68168, 1111296)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = e5
	qC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qD = *(*int64)(unsafe.Add(a, uint32(l6)))
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = qC
	Fn1159(m, b+7744, b+3536, b+3520, b+3504)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qH
b5:
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qQ
	kd = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if kd == 0 {
		goto b6
	}
	qR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = qU
	Fn1867(m, b+5440, b+3440, 68168, 1111368)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = fg
	fh = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = fe
	qV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = qV
	Fn1159(m, b+7744, b+3424, b+3408, b+3392)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = qY
b7:
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = q5
b8:
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = rB
	goto ah
b1:
	q6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = q9
	Fn1867(m, b+5440, b+3888, 68168, 1260336)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fs
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = ft
	fu = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fr
	ra = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ra
	Fn1159(m, b+7744, b+3872, b+3856, b+3840)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = rf
	Fn252(m, b+7744, l2, b+3824)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = rl
	Fn1867(m, b+5424, b+3808, 68168, 1260408)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fv
	rm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rn = *(*int64)(unsafe.Add(a, uint32(l6)))
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = rm
	Fn1159(m, b+7744, b+3792, b+3776, b+3760)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = rv
	Fn1867(m, b+5408, b+3744, 68168, 1260480)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fy
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = fz
	fA = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = fx
	rw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = rx
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = rw
	Fn1159(m, b+7744, b+3728, b+3712, b+3696)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rz
	goto b8
b2:
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	cI = 72
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1)+uint32(_consts[127]))))
	aR = cH * 12
	P = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[128])))
	jS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[129])))
	if uint32(jS) <= uint32(P) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[128]))) = P + cJ
	jT = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(jT+int32(uint32(P)>>4)))) = uint8(cI)
	v = P
ca:
	Q = cG + v
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	eW = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = eW
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = eW
	cK = b + 3616
	f = *(*float64)(unsafe.Add(a, uint32(cK)))
	eY = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	eZ = eY + -1
	if 3 < uint64(eZ) {
		goto q
	}
	switch base.I32_wrap_i64(eZ) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cb
	}
	e0 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(e0) {
		goto cc
	}
	e1 = e0
cd:
	az = e1
ai:
	jX = 0
	jY = *(*int32)(unsafe.Add(a, _consts[71]))
	cO = jY + v
	*(*int32)(unsafe.Add(a, uint32(cO))) = 1
	if az == 0 {
		goto ce
	}
	e3 = az
cf:
	*(*int64)(unsafe.Add(a, uint32(cO+jX)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	e4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = e4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = base.F64_convert_i32_u(v)
	qn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qo = *(*int64)(unsafe.Add(a, uint32(l6)))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = qn
	Fn804(m, b+7744, b+3600, b+3584)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qr
	goto b3
b9:
	jU = Fn1760(m, cJ, cI)
	a = m.M
	v = jU
	goto ca
q:
	az = eY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto ai
cb:
	if base.F64_ge(f, float64(0)) == 0 {
		goto cg
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto q
	}
cg:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	cN = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ch:
	az = base.I64_extend_i32_u(cN) | -2212217395085312
	goto ai
cc:
	e1 = 9221120237041090560
	goto cd
aj:
	jV = 0
	cL = Fn1738(m, jV, 4)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, _consts[71]))
	aS = cL + jW
	e2 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(f, float64(0))
	if uint64(e2) < 4294967296 {
		goto ci
	}
	cM = 2
cj:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cM
	cN = cL
	goto ch
ci:
	cM = 1
	goto cj
ce:
	e3 = -2243003720663040
	goto cf
b4:
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	cR = 72
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[127]))))
	aU = cQ * 12
	R = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[128])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[129])))
	if uint32(j5) <= uint32(R) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[128]))) = R + cS
	j6 = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(j6+int32(uint32(R)>>4)))) = uint8(cR)
	w = R
cl:
	S = aT + w
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = qJ
	cT = b + 3488
	g = *(*float64)(unsafe.Add(a, uint32(cT)))
	e7 = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	e8 = e7 + -1
	if 3 < uint64(e8) {
		goto r
	}
	switch base.I32_wrap_i64(e8) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cm
	}
	e9 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(e9) {
		goto cn
	}
	fa = e9
co:
	aA = fa
ak:
	ka = 0
	kb = *(*int32)(unsafe.Add(a, _consts[71]))
	cX = kb + w
	*(*int32)(unsafe.Add(a, uint32(cX))) = 1
	if aA == 0 {
		goto cp
	}
	fc = aA
cq:
	*(*int64)(unsafe.Add(a, uint32(cX+ka)+16)) = fc
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	fd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = fd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_convert_i32_u(w)
	qK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qL = *(*int64)(unsafe.Add(a, uint32(l6)))
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = qK
	Fn804(m, b+7744, b+3472, b+3456)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qO
	goto b5
ck:
	j7 = Fn1760(m, cS, cR)
	a = m.M
	w = j7
	goto cl
r:
	aA = e7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto ak
cm:
	if base.F64_ge(g, float64(0)) == 0 {
		goto cr
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto r
	}
cr:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	cW = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
cs:
	aA = base.I64_extend_i32_u(cW) | -2212217395085312
	goto ak
cn:
	fa = 9221120237041090560
	goto co
al:
	j8 = 0
	cU = Fn1738(m, j8, 4)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, _consts[71]))
	aV = cU + j9
	fb = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(g, float64(0))
	if uint64(fb) < 4294967296 {
		goto ct
	}
	cV = 2
cu:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cV
	cW = cU
	goto cs
ct:
	cV = 1
	goto cu
cp:
	fc = -2243003720663040
	goto cq
b6:
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	cZ = 72
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[127]))))
	aW = cY * 12
	T = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[128])))
	kg = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[129])))
	if uint32(kg) <= uint32(T) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[128]))) = T + c0
	kh = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(kh+int32(uint32(T)>>4)))) = uint8(cZ)
	x = T
cw:
	U = aT + x
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	fi = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fi
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = fi
	c1 = b + 3376
	h = *(*float64)(unsafe.Add(a, uint32(c1)))
	fk = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	fl = fk + -1
	if 3 < uint64(fl) {
		goto s
	}
	switch base.I32_wrap_i64(fl) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cx
	}
	fm = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(fm) {
		goto cy
	}
	fn = fm
cz:
	aB = fn
am:
	kl = 0
	km = *(*int32)(unsafe.Add(a, _consts[71]))
	c5 = km + x
	*(*int32)(unsafe.Add(a, uint32(c5))) = 1
	if aB == 0 {
		goto cA
	}
	fp = aB
cB:
	*(*int64)(unsafe.Add(a, uint32(c5+kl)+16)) = fp
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	fq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = fq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = base.F64_convert_i32_u(x)
	qZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	q0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = qZ
	Fn804(m, b+7744, b+3360, b+3344)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = q3
	goto b7
cv:
	ki = Fn1760(m, c0, cZ)
	a = m.M
	x = ki
	goto cw
s:
	aB = fk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto am
cx:
	if base.F64_ge(h, float64(0)) == 0 {
		goto cC
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto s
	}
cC:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	c4 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
cD:
	aB = base.I64_extend_i32_u(c4) | -2212217395085312
	goto am
cy:
	fn = 9221120237041090560
	goto cz
an:
	kj = 0
	c2 = Fn1738(m, kj, 4)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, _consts[71]))
	aX = c2 + kk
	fo = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(h, float64(0))
	if uint64(fo) < 4294967296 {
		goto cE
	}
	c3 = 2
cF:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c3
	c4 = c2
	goto cD
cE:
	c3 = 1
	goto cF
cA:
	fp = -2243003720663040
	goto cB
bT:
	rR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = rU
	Fn1867(m, b+7744, b+3328, 68168, 1260552)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bL
	fE = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = fE
	fF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bL
	rV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = rV
	Fn1159(m, b+7744, b+3312, b+3296, b+3280)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rY
	goto f
bU:
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	c8 = 72
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[127]))))
	aY = c7 * 12
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[128])))
	kz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[129])))
	if uint32(kz) <= uint32(V) {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[128]))) = V + c9
	kA = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(kA+int32(uint32(V)>>4)))) = uint8(c8)
	W = V
cH:
	X = c6 + W
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = -536561674270544
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	fD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = fD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(W)
	rK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	rL = *(*int64)(unsafe.Add(a, uint32(l6)))
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = rK
	Fn804(m, b+7744, b+3200, b+3184)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = rO
	goto bV
cG:
	kB = Fn1760(m, c9, c8)
	a = m.M
	W = kB
	goto cH
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4607182418800017408
	goto a2
aX:
	if bN == 0 {
		goto T
	}
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = sb
	aZ = b + 3072
	bO = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if bO != 1 {
		goto cI
	}
	ik = *(*float64)(unsafe.Add(a, uint32(aZ)))
	il = float64(0)
	Y = base.F64_gt(ik, il) | base.F64_lt(ik, il)
t:
	if Y == 0 {
		goto T
	}
	goto S
cI:
	ck = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if bO&-129 == 67 {
		kI = 0
		kJ = *(*int32)(unsafe.Add(a, _consts[71]))
		kK = *(*int32)(unsafe.Add(a, uint32(kJ+base.I32_trunc_sat_f64_u(ck))))
		Y = base.B2i32(kK != kI)
		goto t
	}
	if bO == 4 {
		Y = base.F64_ne(ck, float64(0))
		goto t
	}
	Y = base.B2i32(base.I32_trunc_sat_f64_u(ck) != 0)
	goto t
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 37
	cm = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cm
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	r = e + l2
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2048)))
	cn = *(*float64)(unsafe.Add(a, uint32(r)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.I64_extend_i32_u(a8) & 255
	if 1 < uint32((a8+-1)&255) {
		goto cJ
	}
	iu = float64(0)
	if base.F64_gt(cn, iu)|base.F64_lt(cn, iu) != 1 {
		goto u
	}
	goto c
bv:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = sq
	Fn477(m, b+7744, b+832)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto bw
bx:
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = sF
	Fn1167(m, b+7744, b+736)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sH
	goto by
ad:
	sN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = sO
	Fn1867(m, b+7744, b+688, 84016, 1112160)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fP
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = sP
	if base.I32_wrap_i64(fP) != 72 {
		goto cK
	}
	kZ = 0
	dd = *(*int32)(unsafe.Add(a, _consts[71]))
	zs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	k0 = *(*int32)(unsafe.Add(a, uint32(dd+base.I32_trunc_sat_f64_u(zs))+12))
	if k0 == kZ {
		goto cL
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fQ
	Fn1867(m, b+7744, b+608, 68168, 1112232)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = sT
	Fn1159(m, b+7744, b+592, b+576, b+560)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = sV
cM:
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = s4
cN:
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tc
	goto ae
bz:
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = sM
	dc = Fn1862(m, b+720, b+704)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 2
	if dc == -1 {
		goto cO
	}
	ip = float64(0)
cP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ip
	if dc != -1 {
		goto ae
	}
	goto ad
bA:
	io = float64(1)
	goto bB
cO:
	ip = float64(1)
	goto cP
cK:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fZ
	Fn1867(m, b+5408, b+672, 68168, 1260696)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f1
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s8
	Fn1159(m, b+7744, b+656, b+640, b+624)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ta
	goto cN
cL:
	de = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	df = 72
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[127]))))
	a0 = de * 12
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[128])))
	k3 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[129])))
	if uint32(k3) <= uint32(Z) {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[128]))) = Z + dg
	k4 = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(k4+int32(uint32(Z)>>4)))) = uint8(df)
	y = Z
cR:
	aa = dd + y
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sX
	dh = b + 544
	i = *(*float64)(unsafe.Add(a, uint32(dh)))
	fS = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	fT = fS + -1
	if 3 < uint64(fT) {
		goto v
	}
	switch base.I32_wrap_i64(fT) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto cS
	}
	fU = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(fU) {
		goto cT
	}
	fV = fU
cU:
	aC = fV
ao:
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[71]))
	dl = k9 + y
	*(*int32)(unsafe.Add(a, uint32(dl))) = 1
	if aC == 0 {
		goto cV
	}
	fX = aC
cW:
	*(*int64)(unsafe.Add(a, uint32(dl+k8)+16)) = fX
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.F64_convert_i32_u(y)
	fY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fY
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s0
	Fn804(m, b+7744, b+528, b+512)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s2
	goto cM
cQ:
	k5 = Fn1760(m, dg, df)
	a = m.M
	y = k5
	goto cR
v:
	aC = fS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto ao
cS:
	if base.F64_ge(i, float64(0)) == 0 {
		goto cX
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto v
	}
cX:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	dk = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
cY:
	aC = base.I64_extend_i32_u(dk) | -2212217395085312
	goto ao
cT:
	fV = 9221120237041090560
	goto cU
ap:
	k6 = 0
	di = Fn1738(m, k6, 4)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, _consts[71]))
	a1 = di + k7
	fW = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(i, float64(0))
	if uint64(fW) < 4294967296 {
		goto cZ
	}
	dj = 2
c0:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dj
	dk = di
	goto cY
cZ:
	dj = 1
	goto c0
cV:
	fX = -2243003720663040
	goto cW
af:
	tq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = tt
	Fn1867(m, b+5456, b+400, 84232, 1112880)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	tu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = tx
	Fn51(m, b+7744, l2, b+384, b+368)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tz
	goto n
bC:
	if bR == 0 {
		goto n
	}
	to = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = tp
	a2 = b + 416
	bS = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if bS != 1 {
		goto c1
	}
	is = *(*float64)(unsafe.Add(a, uint32(a2)))
	it = float64(0)
	ab = base.F64_gt(is, it) | base.F64_lt(is, it)
w:
	if ab == 0 {
		goto n
	}
	goto af
c1:
	cl = *(*float64)(unsafe.Add(a, uint32(a2)))
	if bS&-129 == 67 {
		lg = 0
		lh = *(*int32)(unsafe.Add(a, _consts[71]))
		li = *(*int32)(unsafe.Add(a, uint32(lh+base.I32_trunc_sat_f64_u(cl))))
		ab = base.B2i32(li != lg)
		goto w
	}
	if bS == 4 {
		ab = base.F64_ne(cl, float64(0))
		goto w
	}
	ab = base.B2i32(base.I32_trunc_sat_f64_u(cl) != 0)
	goto w
bD:
	tX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t0
	Fn1867(m, b+5376, b+288, 68168, 1261128)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	gk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = gk
	gl = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = gl
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t3
	Fn1159(m, b+7744, b+272, b+256, b+240)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t6
	goto bG
bE:
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	do = 72
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(dn<<1)+uint32(_consts[127]))))
	a3 = dn * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[128])))
	lr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	if uint32(lr) <= uint32(ac) {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[128]))) = ac + dp
	ls = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(ls+int32(uint32(ac)>>4)))) = uint8(do)
	z = ac
c3:
	ad = dm + z
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	gb = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = gb
	gc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gb
	dq = b + 160
	j = *(*float64)(unsafe.Add(a, uint32(dq)))
	gd = *(*int64)(unsafe.Add(a, uint32(dq)+8))
	ge = gd + -1
	if 3 < uint64(ge) {
		goto x
	}
	switch base.I32_wrap_i64(ge) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto c4
	}
	gf = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(gf) {
		goto c5
	}
	gg = gf
c6:
	aD = gg
aq:
	lw = 0
	lx = *(*int32)(unsafe.Add(a, _consts[71]))
	du = lx + z
	*(*int32)(unsafe.Add(a, uint32(du))) = 1
	if aD == 0 {
		goto c7
	}
	gi = aD
c8:
	*(*int64)(unsafe.Add(a, uint32(du+lw)+16)) = gi
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	gj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = base.F64_convert_i32_u(z)
	tQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	tR = *(*int64)(unsafe.Add(a, uint32(l6)))
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = tS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = tQ
	Fn804(m, b+7744, b+144, b+128)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = tU
	goto bF
c2:
	lt = Fn1760(m, dp, do)
	a = m.M
	z = lt
	goto c3
x:
	aD = gd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto aq
c4:
	if base.F64_ge(j, float64(0)) == 0 {
		goto c9
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto x
	}
c9:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto ar
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto ar
	}
	dt = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
da:
	aD = base.I64_extend_i32_u(dt) | -2212217395085312
	goto aq
c5:
	gg = 9221120237041090560
	goto c6
ar:
	lu = 0
	dr = Fn1738(m, lu, 4)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, _consts[71]))
	a4 = dr + lv
	gh = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(a4))) = base.F64_lt(j, float64(0))
	if uint64(gh) < 4294967296 {
		goto db
	}
	ds = 2
dc:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ds
	dt = dr
	goto da
db:
	ds = 1
	goto dc
c7:
	gi = -2243003720663040
	goto c8
bH:
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ue
	goto b
u:
	uh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = uk
	Fn25(m, b+7744, b+2816, b+2800)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if 1 < uint64(gm+-1) {
		goto dd
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	iy = float64(0)
	if base.F64_gt(ix, iy)|base.F64_lt(ix, iy) != 1 {
		goto c
	}
de:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cm
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2064)))
	gn = base.I64_extend_i32_u(dv)
	cq = *(*float64)(unsafe.Add(a, uint32(r)+2056))
	if gn&127 != 67 {
		goto as
	}
	s = base.I32_trunc_sat_f64_u(cq)
	lJ = *(*int32)(unsafe.Add(a, _consts[165]))
	if lJ != s {
		goto df
	}
	lK = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = lK
df:
	lL = *(*int32)(unsafe.Add(a, _consts[167]))
	if lL != s {
		goto dg
	}
	lM = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = lM
dg:
	lN = *(*int32)(unsafe.Add(a, _consts[169]))
	if lN != s {
		goto dh
	}
	lO = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = lO
dh:
	lP = *(*int32)(unsafe.Add(a, _consts[171]))
	if lP != s {
		goto di
	}
	lQ = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = lQ
di:
	lR = *(*int32)(unsafe.Add(a, _consts[173]))
	if lR != s {
		goto dj
	}
	lS = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = lS
dj:
	lT = *(*int32)(unsafe.Add(a, _consts[175]))
	if lT != s {
		goto dk
	}
	lU = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = lU
dk:
	lV = *(*int32)(unsafe.Add(a, _consts[177]))
	if lV != s {
		goto dl
	}
	lW = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = lW
dl:
	lX = *(*int32)(unsafe.Add(a, _consts[179]))
	if lX != s {
		goto as
	}
	lY = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = lY
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gn & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cq
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = uo
	Fn1867(m, b+5600, b+2768, 82376, 1113024)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if dv&255 != 1 {
		goto at
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if up != 1 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	zv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(cq, zv)
dm:
	uw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ux
	Fn1867(m, b+7744, b+2720, 84256, 1113096)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gp
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if uz != 1 {
		goto au
	}
	if gp != 1 {
		goto au
	}
	zw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	zx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_gt(zw, zx) == 0 {
		goto av
	}
y:
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = uM
	Fn1867(m, b+7744, b+2640, 82888, 1113240)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gq
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uN
	if base.I32_wrap_i64(gq) != 1 {
		goto dn
	}
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uP
do:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(iF, float64(1))
	uS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uS
	gr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gr
	if base.I32_wrap_i64(gr) == 0 {
		goto bp
	}
	uT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = uW
	Fn529(m, b+7744, b+2608, 82888, b+2592, 1113312, 1)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iF
	mk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if mk == 0 {
		goto bo
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = u2
	Fn529(m, b+7744, b+2576, 83904, b+2560, 1113384, 1)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = u6
	Fn1867(m, b+7744, b+2544, 83800, 1113456)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gs
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = u7
	if base.I32_wrap_i64(gs) != 72 {
		goto dp
	}
	zy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	mn = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(zy))+12))
	if mn == 0 {
		goto dq
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gt
	Fn1867(m, b+7744, b+2464, 68168, 1113528)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bX
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = vb
	Fn1159(m, b+7744, b+2448, b+2432, b+2416)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = vd
dr:
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vm
ds:
	vv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = vy
	Fn1867(m, b+7744, b+2352, 80136, 1113600)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gE
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = vA
	Fn1867(m, b+7744, b+2336, 83904, 1113672)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = gH
	vB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = vE
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gG
	Fn47(m, b+7744, l2, b+2320, b+2304, b+2288)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	vF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = vM
	Fn353(m, b+7744, l2, b+2272, b+2256, b+2240, b+2224)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if mE != 72 {
		goto dt
	}
	zz = *(*float64)(unsafe.Add(a, uint32(l6)))
	mF = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(zz))+12))
	if mF == 0 {
		goto du
	}
	vN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = vQ
	Fn1867(m, b+5424, b+2144, 68168, 1113744)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	gI = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = gI
	gJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gL
	vR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	vS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = vR
	Fn1159(m, b+5456, b+2128, b+2112, b+2096)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
dv:
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vX
dw:
	mS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if mS == 0 {
		goto dx
	}
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = v9
	bg = b + 2032
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh < 6 {
		goto aw
	}
	if bh&2147483519 == 67 {
		goto aw
	}
	zA = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.B2i32(bh != 7)|base.B2i32(base.I32_trunc_sat_f64_u(zA) != 0) != 0 {
		bi = bg
		goto dy
	}
aw:
	bi = b + 2016
dy:
	wa = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wb
	goto b
cJ:
	if a8&255 == 0 {
		goto u
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ug
	a9 = b + 2832
	bT = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if bT != 1 {
		goto dz
	}
	iv = *(*float64)(unsafe.Add(a, uint32(a9)))
	iw = float64(0)
	ae = base.F64_gt(iv, iw) | base.F64_lt(iv, iw)
z:
	if ae != 0 {
		goto c
	}
	goto u
dz:
	co = *(*float64)(unsafe.Add(a, uint32(a9)))
	if bT&-129 == 67 {
		lC = 0
		lD = *(*int32)(unsafe.Add(a, _consts[71]))
		lE = *(*int32)(unsafe.Add(a, uint32(lD+base.I32_trunc_sat_f64_u(co))))
		ae = base.B2i32(lE != lC)
		goto z
	}
	if bT == 4 {
		ae = base.F64_ne(co, float64(0))
		goto z
	}
	ae = base.B2i32(base.I32_trunc_sat_f64_u(co) != 0)
	goto z
dd:
	if gm == 0 {
		goto c
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = um
	ba = b + 2784
	bU = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if bU != 1 {
		goto dA
	}
	iz = *(*float64)(unsafe.Add(a, uint32(ba)))
	iA = float64(0)
	af = base.F64_gt(iz, iA) | base.F64_lt(iz, iA)
A:
	if af == 0 {
		goto c
	}
	goto de
dA:
	cp = *(*float64)(unsafe.Add(a, uint32(ba)))
	if bU&-129 == 67 {
		lG = 0
		lH = *(*int32)(unsafe.Add(a, _consts[71]))
		lI = *(*int32)(unsafe.Add(a, uint32(lH+base.I32_trunc_sat_f64_u(cp))))
		af = base.B2i32(lI != lG)
		goto A
	}
	if bU == 4 {
		af = base.F64_ne(cp, float64(0))
		goto A
	}
	af = base.B2i32(base.I32_trunc_sat_f64_u(cp) != 0)
	goto A
at:
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ut
	Fn1037(m, b+7744, b+2752, b+2736)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uv
	goto dm
av:
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = uF
	Fn1867(m, b+7744, b+2672, 81128, 1113168)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bV
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uG
	if 1 < uint64(bV+-1) {
		goto dB
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	iC = float64(0)
	if base.F64_gt(iB, iC)|base.F64_lt(iB, iC) != 1 {
		goto c
	}
	goto y
au:
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = uD
	mb = Fn1862(m, b+2704, b+2688)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb == 1 {
		goto y
	}
	goto av
dB:
	if bV == 0 {
		goto c
	}
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = uI
	bb = b + 2656
	bW = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if bW != 1 {
		goto dC
	}
	iD = *(*float64)(unsafe.Add(a, uint32(bb)))
	iE = float64(0)
	ag = base.F64_gt(iD, iE) | base.F64_lt(iD, iE)
B:
	if ag == 0 {
		goto c
	}
	goto y
dC:
	cr = *(*float64)(unsafe.Add(a, uint32(bb)))
	if bW&-129 == 67 {
		me = 0
		mf = *(*int32)(unsafe.Add(a, _consts[71]))
		mg = *(*int32)(unsafe.Add(a, uint32(mf+base.I32_trunc_sat_f64_u(cr))))
		ag = base.B2i32(mg != me)
		goto B
	}
	if bW == 4 {
		ag = base.F64_ne(cr, float64(0))
		goto B
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(cr) != 0)
	goto B
dn:
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = uR
	Fn477(m, b+7744, b+2624)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto do
dp:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gC
	Fn1867(m, b+5376, b+2528, 68168, 1261200)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = vs
	Fn1159(m, b+7744, b+2512, b+2496, b+2480)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = vu
	goto ds
dq:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	dx = 72
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1)+uint32(_consts[127]))))
	bc = dw * 12
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[128])))
	mq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[129])))
	if uint32(mq) <= uint32(ah) {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[128]))) = ah + dy
	mr = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(mr+int32(uint32(ah)>>4)))) = uint8(dx)
	A = ah
dE:
	ai = e + A
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = vf
	dz = b + 2400
	k = *(*float64)(unsafe.Add(a, uint32(dz)))
	gv = *(*int64)(unsafe.Add(a, uint32(dz)+8))
	gw = gv + -1
	if 3 < uint64(gw) {
		goto C
	}
	switch base.I32_wrap_i64(gw) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto dF
	}
	gx = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(gx) {
		goto dG
	}
	gy = gx
dH:
	aE = gy
ax:
	mv = 0
	mw = *(*int32)(unsafe.Add(a, _consts[71]))
	dD = mw + A
	*(*int32)(unsafe.Add(a, uint32(dD))) = 1
	if aE == 0 {
		goto dI
	}
	gA = aE
dJ:
	*(*int64)(unsafe.Add(a, uint32(dD+mv)+16)) = gA
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = base.F64_convert_i32_u(A)
	gB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gB
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = vi
	Fn804(m, b+7744, b+2384, b+2368)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = vk
	goto dr
dD:
	ms = Fn1760(m, dy, dx)
	a = m.M
	A = ms
	goto dE
C:
	aE = gv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto ax
dF:
	if base.F64_ge(k, float64(0)) == 0 {
		goto dK
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto C
	}
dK:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto ay
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto ay
	}
	dC = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
dL:
	aE = base.I64_extend_i32_u(dC) | -2212217395085312
	goto ax
dG:
	gy = 9221120237041090560
	goto dH
ay:
	mt = 0
	dA = Fn1738(m, mt, 4)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, _consts[71]))
	bd = dA + mu
	gz = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(k, float64(0))
	if uint64(gz) < 4294967296 {
		goto dM
	}
	dB = 2
dN:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = dB
	dC = dA
	goto dL
dM:
	dB = 1
	goto dN
dI:
	gA = -2243003720663040
	goto dJ
dt:
	vY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = v1
	Fn1867(m, b+7744, b+2208, 68168, 1261272)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gW
	gX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = gX
	gY = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gV
	v2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	v3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = v3
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = v2
	Fn1159(m, b+7744, b+2192, b+2176, b+2160)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = v5
	goto dw
du:
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	dF = 72
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[127]))))
	be = dE * 12
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
	mI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[129])))
	if uint32(mI) <= uint32(aj) {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128]))) = aj + dG
	mJ = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(mJ+int32(uint32(aj)>>4)))) = uint8(dF)
	B = aj
dP:
	ak = e + B
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	gM = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = gM
	gN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gM
	dH = b + 2080
	l = *(*float64)(unsafe.Add(a, uint32(dH)))
	gO = *(*int64)(unsafe.Add(a, uint32(dH)+8))
	gP = gO + -1
	if 3 < uint64(gP) {
		goto D
	}
	switch base.I32_wrap_i64(gP) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto dQ
	}
	gQ = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(gQ) {
		goto dR
	}
	gR = gQ
dS:
	aF = gR
az:
	mN = 0
	mO = *(*int32)(unsafe.Add(a, _consts[71]))
	dL = mO + B
	*(*int32)(unsafe.Add(a, uint32(dL))) = 1
	if aF == 0 {
		goto dT
	}
	gT = aF
dU:
	*(*int64)(unsafe.Add(a, uint32(dL+mN)+16)) = gT
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	gU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = gU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = base.F64_convert_i32_u(B)
	vT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	vU = *(*int64)(unsafe.Add(a, uint32(l6)))
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = vV
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = vU
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = vT
	Fn804(m, b+5456, b+2064, b+2048)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto dv
dO:
	mK = Fn1760(m, dG, dF)
	a = m.M
	B = mK
	goto dP
D:
	aF = gO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto az
dQ:
	if base.F64_ge(l, float64(0)) == 0 {
		goto dV
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto D
	}
dV:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto aA
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto aA
	}
	dK = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
dW:
	aF = base.I64_extend_i32_u(dK) | -2212217395085312
	goto az
dR:
	gR = 9221120237041090560
	goto dS
aA:
	mL = 0
	dI = Fn1738(m, mL, 4)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, _consts[71]))
	bf = dI + mM
	gS = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = gS
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(l, float64(0))
	if uint64(gS) < 4294967296 {
		goto dX
	}
	dJ = 2
dY:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dJ
	dK = dI
	goto dW
dX:
	dJ = 1
	goto dY
dT:
	gT = -2243003720663040
	goto dU
dx:
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wd
	goto b
g:
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = wt
	Fn845(m, b+7744, b+1984, b+1968)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wv
	goto V
a5:
	if bj != 1 {
		goto g
	}
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if wp != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 1
	zB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_add(iG, zB)
	goto V
W:
	wB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = wE
	Fn1867(m, b+7744, b+1904, 83160, 1113888)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g1
	wF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = wG
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g0
	Fn51(m, b+7744, l2, b+1888, b+1872)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto i
a7:
	if bZ == 0 {
		goto i
	}
	wz = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = wA
	bk = b + 1920
	b0 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	if b0 != 1 {
		goto dZ
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(bk)))
	iK = float64(0)
	al = base.F64_gt(iJ, iK) | base.F64_lt(iJ, iK)
E:
	if al == 0 {
		goto i
	}
	goto W
dZ:
	cs = *(*float64)(unsafe.Add(a, uint32(bk)))
	if b0&-129 == 67 {
		m6 = 0
		m7 = *(*int32)(unsafe.Add(a, _consts[71]))
		m8 = *(*int32)(unsafe.Add(a, uint32(m7+base.I32_trunc_sat_f64_u(cs))))
		al = base.B2i32(m8 != m6)
		goto E
	}
	if b0 == 4 {
		al = base.F64_ne(cs, float64(0))
		goto E
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(cs) != 0)
	goto E
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 2
	zD = *(*float64)(unsafe.Add(a, uint32(l7)))
	dP = base.I32_trunc_sat_f64_u(zD)
	if dP != 0 {
		goto d0
	}
	iL = float64(0)
d1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = iL
	if dP == 0 {
		goto ba
	}
	goto a9
d0:
	iL = float64(1)
	goto d1
Z:
	d0 = 72
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<1)+uint32(_consts[127]))))
	br = d1 * 12
	as = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[128])))
	nV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[129])))
	if uint32(nV) <= uint32(as) {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[128]))) = as + d2
	nW = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(nW+int32(uint32(as)>>4)))) = uint8(d0)
	D = as
d3:
	at = e + D
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	hr = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = hr
	hs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hr
	d3 = b + 1024
	o = *(*float64)(unsafe.Add(a, uint32(d3)))
	ht = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	hu = ht + -1
	if 3 < uint64(hu) {
		goto F
	}
	switch base.I32_wrap_i64(hu) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto d4
	}
	hv = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(hv) {
		goto d5
	}
	hw = hv
d6:
	aI = hw
aB:
	n0 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[71]))
	d7 = n1 + D
	*(*int32)(unsafe.Add(a, uint32(d7))) = 1
	if aI == 0 {
		goto d7
	}
	hy = aI
d8:
	*(*int64)(unsafe.Add(a, uint32(d7+n0)+16)) = hy
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = u
	hz = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = hz
	hA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = hA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = base.F64_convert_i32_u(D)
	hB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hB
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = x6
	Fn214(m, b+7744, b+1008, b+992, b+976, b+960)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hD
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	Fn471(m, b+4672, b+944, b+928, b+912, b+896)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = x8
	Fn1756(m, b+880)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	Fn1758(m, 42, 67216)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	wQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = wR
	Fn1867(m, b+7744, b+1792, 83048, 1114032)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g3
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wS
	if base.I32_wrap_i64(g3) != 1 {
		goto ea
	}
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = wU
eb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	zE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(zE, float64(-1))
	wX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wX
	g4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g4
	if base.I32_wrap_i64(g4) == 0 {
		goto d9
	}
	wY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = w1
	Fn529(m, b+7744, b+1760, 83048, b+1744, 1114104, 1)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	iQ = float64(0)
	zF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_eq(zF, iQ) != 0 {
		goto ec
	}
	iR = iQ
ed:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iR
	goto j
bb:
	if b2 == 0 {
		goto j
	}
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = wP
	bl = b + 1808
	b3 = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if b3 != 1 {
		goto ee
	}
	iO = *(*float64)(unsafe.Add(a, uint32(bl)))
	iP = float64(0)
	am = base.F64_gt(iO, iP) | base.F64_lt(iO, iP)
G:
	if am == 0 {
		goto j
	}
	goto X
ee:
	ct = *(*float64)(unsafe.Add(a, uint32(bl)))
	if b3&-129 == 67 {
		nd = 0
		ne = *(*int32)(unsafe.Add(a, _consts[71]))
		nf = *(*int32)(unsafe.Add(a, uint32(ne+base.I32_trunc_sat_f64_u(ct))))
		am = base.B2i32(nf != nd)
		goto G
	}
	if b3 == 4 {
		am = base.F64_ne(ct, float64(0))
		goto G
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(ct) != 0)
	goto G
ea:
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = wW
	Fn477(m, b+7744, b+1776)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto eb
ec:
	iR = float64(1)
	goto ed
Y:
	w7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = xa
	Fn26(m, b+7744, l2, b+1712, b+1696)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto k
bc:
	if b4 == 0 {
		goto k
	}
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = w6
	bm = b + 1728
	b5 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if b5 != 1 {
		goto ef
	}
	iU = *(*float64)(unsafe.Add(a, uint32(bm)))
	iV = float64(0)
	an = base.F64_gt(iU, iV) | base.F64_lt(iU, iV)
H:
	if an == 0 {
		goto k
	}
	goto Y
ef:
	cu = *(*float64)(unsafe.Add(a, uint32(bm)))
	if b5&-129 == 67 {
		nj = 0
		nk = *(*int32)(unsafe.Add(a, _consts[71]))
		nl = *(*int32)(unsafe.Add(a, uint32(nk+base.I32_trunc_sat_f64_u(cu))))
		an = base.B2i32(nl != nj)
		goto H
	}
	if b5 == 4 {
		an = base.F64_ne(cu, float64(0))
		goto H
	}
	an = base.B2i32(base.I32_trunc_sat_f64_u(cu) != 0)
	goto H
l:
	ns = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ns != 72 {
		goto eg
	}
	zG = *(*float64)(unsafe.Add(a, uint32(l6)))
	nt = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(zG))+12))
	if nt == 0 {
		goto eh
	}
	xf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = xi
	Fn1867(m, b+7744, b+1568, 68168, 1114320)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b7
	g8 = 4680528090709884928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = g8
	g9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b7
	xj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	xk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = xk
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = xj
	Fn1159(m, b+7744, b+1552, b+1536, b+1520)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xm
ei:
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xt
	goto m
bd:
	if aG == 0 {
		goto l
	}
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = xe
	bn = b + 1648
	b6 = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if b6 != 1 {
		goto ej
	}
	iY = *(*float64)(unsafe.Add(a, uint32(bn)))
	iZ = float64(0)
	ao = base.F64_gt(iY, iZ) | base.F64_lt(iY, iZ)
I:
	if ao != 0 {
		goto m
	}
	goto l
ej:
	cv = *(*float64)(unsafe.Add(a, uint32(bn)))
	if b6&-129 == 67 {
		np = 0
		nq = *(*int32)(unsafe.Add(a, _consts[71]))
		nr = *(*int32)(unsafe.Add(a, uint32(nq+base.I32_trunc_sat_f64_u(cv))))
		ao = base.B2i32(nr != np)
		goto I
	}
	if b6 == 4 {
		ao = base.F64_ne(cv, float64(0))
		goto I
	}
	ao = base.B2i32(base.I32_trunc_sat_f64_u(cv) != 0)
	goto I
eg:
	xu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = xx
	Fn1867(m, b+5376, b+1632, 68168, 1261344)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	hj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = hj
	hk = 4680528090709884928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = hk
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	xB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = xB
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = xA
	Fn1159(m, b+7744, b+1616, b+1600, b+1584)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xD
	goto m
eh:
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	dR = 72
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dQ<<1)+uint32(_consts[127]))))
	bo = dQ * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[128])))
	nw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[129])))
	if uint32(nw) <= uint32(ap) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[128]))) = ap + dS
	nx = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(ap)>>4)))) = uint8(dR)
	C = ap
el:
	aq = e + C
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ha = 4680528090709884928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = ha
	hb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ha
	dT = b + 1504
	n = *(*float64)(unsafe.Add(a, uint32(dT)))
	hc = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	hd = hc + -1
	if 3 < uint64(hd) {
		goto J
	}
	switch base.I32_wrap_i64(hd) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto em
	}
	he = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(he) {
		goto en
	}
	hf = he
eo:
	aH = hf
aC:
	nB = 0
	nC = *(*int32)(unsafe.Add(a, _consts[71]))
	dX = nC + C
	*(*int32)(unsafe.Add(a, uint32(dX))) = 1
	if aH == 0 {
		goto ep
	}
	hh = aH
eq:
	*(*int64)(unsafe.Add(a, uint32(dX+nB)+16)) = hh
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	hi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = hi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(C)
	xn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	xo = *(*int64)(unsafe.Add(a, uint32(l6)))
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = xp
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = xo
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = xn
	Fn804(m, b+7744, b+1488, b+1472)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xr
	goto ei
ek:
	ny = Fn1760(m, dS, dR)
	a = m.M
	C = ny
	goto el
J:
	aH = hc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto aC
em:
	if base.F64_ge(n, float64(0)) == 0 {
		goto er
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto J
	}
er:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto aD
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto aD
	}
	dW = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
es:
	aH = base.I64_extend_i32_u(dW) | -2212217395085312
	goto aC
en:
	hf = 9221120237041090560
	goto eo
aD:
	nz = 0
	dU = Fn1738(m, nz, 4)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, _consts[71]))
	bp = dU + nA
	hg = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(n, float64(0))
	if uint64(hg) < 4294967296 {
		goto et
	}
	dV = 2
eu:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = dV
	dW = dU
	goto es
et:
	dV = 1
	goto eu
ep:
	hh = -2243003720663040
	goto eq
be:
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = xH
	Fn1167(m, b+7744, b+1440)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hm
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = xI
	zI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	dY = base.B2i32(hm != 1)
	i1 = zI
	goto bf
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 4607182418800017408
	goto bl
bg:
	if ca == 0 {
		goto ab
	}
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = x5
	bq = b + 1248
	cb = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	if cb != 1 {
		goto ev
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(bq)))
	i5 = float64(0)
	ar = base.F64_gt(i4, i5) | base.F64_lt(i4, i5)
K:
	if ar == 0 {
		goto ab
	}
	goto aa
ev:
	cw = *(*float64)(unsafe.Add(a, uint32(bq)))
	if cb&-129 == 67 {
		nR = 0
		nS = *(*int32)(unsafe.Add(a, _consts[71]))
		nT = *(*int32)(unsafe.Add(a, uint32(nS+base.I32_trunc_sat_f64_u(cw))))
		ar = base.B2i32(nT != nR)
		goto K
	}
	if cb == 4 {
		ar = base.F64_ne(cw, float64(0))
		goto K
	}
	ar = base.B2i32(base.I32_trunc_sat_f64_u(cw) != 0)
	goto K
d2:
	nX = Fn1760(m, d2, d0)
	a = m.M
	D = nX
	goto d3
F:
	aI = ht<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto aB
d4:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ew
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto F
	}
ew:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aE
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aE
	}
	d6 = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
ex:
	aI = base.I64_extend_i32_u(d6) | -2212217395085312
	goto aB
d5:
	hw = 9221120237041090560
	goto d6
aE:
	nY = 0
	d4 = Fn1738(m, nY, 4)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, _consts[71]))
	bs = d4 + nZ
	hx = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.F64_lt(o, float64(0))
	if uint64(hx) < 4294967296 {
		goto ey
	}
	d5 = 2
ez:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = d5
	d6 = d4
	goto ex
ey:
	d5 = 1
	goto ez
d7:
	hy = -2243003720663040
	goto d8
bh:
	yo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = yr
	Fn1867(m, b+7744, b+1232, 68168, 1261416)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hQ
	hR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = hR
	hS = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hP
	ys = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	yt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = yt
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ys
	Fn1159(m, b+7744, b+1216, b+1200, b+1184)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = yv
	goto bk
bi:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	d9 = 72
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d8<<1)+uint32(_consts[127]))))
	bt = d8 * 12
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[128])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[129])))
	if uint32(n9) <= uint32(au) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[128]))) = au + ea
	oa = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(oa+int32(uint32(au)>>4)))) = uint8(d9)
	E = au
eB:
	av = e + E
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	hG = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = hG
	hH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hG
	eb = b + 1104
	p = *(*float64)(unsafe.Add(a, uint32(eb)))
	hI = *(*int64)(unsafe.Add(a, uint32(eb)+8))
	hJ = hI + -1
	if 3 < uint64(hJ) {
		goto L
	}
	switch base.I32_wrap_i64(hJ) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto eC
	}
	hK = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(hK) {
		goto eD
	}
	hL = hK
eE:
	aJ = hL
aF:
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[71]))
	ef = of + E
	*(*int32)(unsafe.Add(a, uint32(ef))) = 1
	if aJ == 0 {
		goto eF
	}
	hN = aJ
eG:
	*(*int64)(unsafe.Add(a, uint32(ef+oe)+16)) = hN
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	hO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = hO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = base.F64_convert_i32_u(E)
	yh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	yi = *(*int64)(unsafe.Add(a, uint32(l6)))
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = yj
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = yi
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = yh
	Fn804(m, b+7744, b+1088, b+1072)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = yl
	goto bj
eA:
	ob = Fn1760(m, ea, d9)
	a = m.M
	E = ob
	goto eB
L:
	aJ = hI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto aF
eC:
	if base.F64_ge(p, float64(0)) == 0 {
		goto eH
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto L
	}
eH:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aG
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aG
	}
	ee = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
eI:
	aJ = base.I64_extend_i32_u(ee) | -2212217395085312
	goto aF
eD:
	hL = 9221120237041090560
	goto eE
aG:
	oc = 0
	ec = Fn1738(m, oc, 4)
	a = m.M
	od = *(*int32)(unsafe.Add(a, _consts[71]))
	bu = ec + od
	hM = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(bu))) = base.F64_lt(p, float64(0))
	if uint64(hM) < 4294967296 {
		goto eJ
	}
	ed = 2
eK:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ed
	ee = ec
	goto eI
eJ:
	ed = 1
	goto eK
eF:
	hN = -2243003720663040
	goto eG
bm:
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yF
	goto b
aY:
	yV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = yY
	Fn1867(m, b+7744, b+3056, 68168, 1260624)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cg
	h4 = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = h4
	h5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cg
	yZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	y0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = y0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = yZ
	Fn1159(m, b+7744, b+3040, b+3024, b+3008)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = y2
	goto a1
aZ:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	ei = 72
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<1)+uint32(_consts[127]))))
	by = eh * 12
	aw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[128])))
	op = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	if uint32(op) <= uint32(aw) {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[128]))) = aw + ej
	oq = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(oq+int32(uint32(aw)>>4)))) = uint8(ei)
	F = aw
eM:
	ax = eg + F
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	hV = 4680519844372676608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = hV
	hW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hV
	ek = b + 2928
	q = *(*float64)(unsafe.Add(a, uint32(ek)))
	hX = *(*int64)(unsafe.Add(a, uint32(ek)+8))
	hY = hX + -1
	if 3 < uint64(hY) {
		goto M
	}
	switch base.I32_wrap_i64(hY) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto eN
	}
	hZ = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(hZ) {
		goto eO
	}
	h0 = hZ
eP:
	aK = h0
aH:
	ou = 0
	ov = *(*int32)(unsafe.Add(a, _consts[71]))
	eo = ov + F
	*(*int32)(unsafe.Add(a, uint32(eo))) = 1
	if aK == 0 {
		goto eQ
	}
	h2 = aK
eR:
	*(*int64)(unsafe.Add(a, uint32(eo+ou)+16)) = h2
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	h3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = h3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_convert_i32_u(F)
	yO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	yP = *(*int64)(unsafe.Add(a, uint32(l6)))
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = yQ
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = yP
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = yO
	Fn804(m, b+7744, b+2912, b+2896)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = yS
	goto a0
eL:
	or = Fn1760(m, ej, ei)
	a = m.M
	F = or
	goto eM
M:
	aK = hX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto aH
eN:
	if base.F64_ge(q, float64(0)) == 0 {
		goto eS
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto M
	}
eS:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aI
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aI
	}
	en = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
eT:
	aK = base.I64_extend_i32_u(en) | -2212217395085312
	goto aH
eO:
	h0 = 9221120237041090560
	goto eP
aI:
	os = 0
	el = Fn1738(m, os, 4)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, _consts[71]))
	bz = el + ot
	h1 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(bz))) = base.F64_lt(q, float64(0))
	if uint64(h1) < 4294967296 {
		goto eU
	}
	em = 2
eV:
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = em
	en = el
	goto eT
eU:
	em = 1
	goto eV
eQ:
	h2 = -2243003720663040
	goto eR
a3:
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zc
	goto b
}
func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, hC, b, dc, h, g, i, k, l, o, p, s, v, aw, bc, bd int32
	var be, dd, hD, hE, de, df, bJ, bf, hF, hG, hH, hI, x, hJ, bg, dg int32
	var dh, hK, di, hL, dj, dk, hM, Q, E, hN, dl, hO, dm, dn, hP, hQ int32
	var hR, do, hS, dp, dq, hT, hU, bK, hV, hW, hX, bh, bL, dr, bM, ax int32
	var bN, hY, hZ, h0, bi, ds, dt, du, h1, h2, h3, h4, h5, h6, h7, h8 int32
	var h9, ia, dv, dw, ib, ic, dx, bO, bP, a5, dy, id, ie, dz, ig, dA int32
	var ih, dB, dC, d, e, c, f, dD, ii, ij, dE, ik, dF, il, dG, dH int32
	var bQ, bj, im, in, io, ip, bk, iq, ir, bl, dI, dJ, dK, bm, is, it int32
	var dL, iu, iv, ap, iw, a6, bR, dM, bS, ix, iy, iz, bT, bU, bV, iA int32
	var iB, dN, dO, iC, iD, iE, iF, iG, iH, iI, bW, iJ, iK, iL, bn, iM int32
	var bX, iN, iO, iP, bo, iQ, iR, dP, dQ, bY, bp, iS, iT, iU, iV, bq int32
	var iW, iX, br, dR, dS, dT, bs, iY, iZ, dU, i0, i1, aq, i2, a7, bZ int32
	var dV, b0, i3, i4, i5, b1, b2, b3, i6, i7, dW, dX, i8, i9, ja, jb int32
	var jc, jd, b4, je, jf, jg, bt, b5, jh, ji, jj, bu, jk, jl, dY, am int32
	var ay, jm, jn, X, jo, jp, jq, jr, b6, aV, az, js, jt, ju, dZ, jv int32
	var jw, jx, jy, ar, jz, b7, jA, jB, jC, bv, jD, jE, j, aA, b8, d0 int32
	var V, Y, jF, jG, jH, jI, jJ, b9, aW, aB, jK, jL, jM, d1, jN, jO int32
	var jP, jQ, an, bw, jR, ca, jS, jT, jU, bx, jV, n, jW, jX, jY, d2 int32
	var d3, jZ, j0, j1, d4, d5, j2, j3, j4, j5, cb, j6, j7, j8, cc, R int32
	var aC, cd, aX, aD, j9, ka, kb, d6, kc, kd, ke, kf, F, ce, as, aE int32
	var kg, kh, ki, d7, kj, kk, kl, km, Z, d8, d9, kn, q, r, B, S int32
	var ko, kp, kq, kr, ea, cf, aF, aY, eb, cg, ks, kt, ku, ec, kv, kw int32
	var kx, ky, t, ch, aG, aZ, kz, kA, kB, ed, kC, kD, kE, kF, a8, u int32
	var ee, ef, kG, a9, a0, kH, at, eg, eh, kI, by, ci, C, aa, cj, kJ int32
	var kK, ei, ck, a1, aH, ej, ek, cl, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var y, el, cm, a2, aI, em, en, cn, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var D, eo, ep, k1, z, A, eq, co, a3, aJ, ao, er, es, cp, k2, k3 int32
	var k4, k5, k6, k7, k8, T, k9, cq, la, lb, lc, cr, ld, le, lf, bz int32
	var lg, cs, lh, li, lj, bA, lk, ll, lm, ln, lo, lp, et, lq, lr, ct int32
	var ls, lt, lu, G, H, I, J, K, L, N, O, lv, lw, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, eu, ev, lx, ly, lz, lA, lB, lC, lD, lE int32
	var cu, lF, lG, lH, bB, lI, cv, lJ, lK, lL, bC, lM, cw, lN, lO, lP int32
	var bD, lQ, lR, lS, ew, ex, cx, ey, ez, lT, cy, lU, lV, lW, lX, lY int32
	var lZ, l4, l5, l6, l7, l8, l9, ma, mb int32
	var w, eA, eB, mc, md, eC, me, mf, eD, mg, mh, cz, mi, mj, cA, eE int64
	var eF, eG, mk, eH, eI, eJ, bE, ml, eK, eL, mm, eM, mn, mo, mp, eN int64
	var eO, eP, eQ, mq, mr, ms, mt, mu, mv, eR, eS, eT, eU, cB, mw, mx int64
	var my, cC, mz, mA, eV, eW, cD, mB, mC, mD, cE, mE, mF, eX, eY, mG int64
	var eZ, mH, mI, mJ, e0, e1, mK, mL, mM, mN, mO, mP, e2, e3, mQ, mR int64
	var e4, e5, mS, mT, e6, e7, mU, mV, e8, mW, mX, cF, e9, mY, mZ, cG int64
	var fa, fb, m0, m1, fc, fd, m2, m3, cH, fe, bF, ff, m4, m5, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, aK, nf, ng, nh, ni, nj, nk, nl, nm int64
	var nn, no, np, nq, nr, ns, nt, nu, nv, nw, fg, fh, nx, fi, ny, nz int64
	var nA, nB, nC, fj, fk, nD, nE, fl, nF, nG, cI, fm, fn, fo, fp, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cJ, aL, nT, nU, nV int64
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, fq int64
	var fr, ob, fs, oc, od, oe, of, og, ft, fu, oh, oi, fv, oj, ok, cK int64
	var ol, om, on, oo, op, oq, or, os, ot, ou, fw, fx, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, fy, fz, oF, oG, oH, oI, oJ, oK, fA, oL int64
	var oM, oN, oO, oP, fB, oQ, oR, oS, aM, oT, oU, oV, oW, oX, oY, oZ int64
	var o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, fC, fD, pb, fE, pc int64
	var pd, pe, pf, pg, ph, pi, aN, pj, cL, fF, pk, pl, pm, pn, po, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, au, fG, pB, pC, pD int64
	var pE, fH, pF, pG, pH, pI, pJ, fI, pK, pL, pM, pN, pO, aO, pP, pQ int64
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6 int64
	var fJ, fK, p7, fL, p8, p9, qa, qb, qc, qd, qe, cM, aP, qf, qg, qh int64
	var qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, fM int64
	var fN, qx, fO, qy, qz, qA, qB, qC, fP, fQ, qD, qE, qF, qG, fR, cN int64
	var fS, qH, qI, fT, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU int64
	var qV, qW, qX, fU, aQ, fV, fW, qY, qZ, q0, q1, q2, q3, q4, q5, q6 int64
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, fX, aR int64
	var fY, fZ, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry int64
	var rz, rA, rB, rC, rD, rE, rF, f0, f1, rG, rH, rI, rJ, f2, aS, f3 int64
	var f4, rK, f5, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX int64
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, bG, f6, f7, r8, r9, f8 int64
	var sa, f9, ga, sb, sc, sd, se, sf, sg, gb, gc, sh, si, sj, sk, bH int64
	var gd, sl, sm, cO, ge, gf, sn, so, sp, sq, cP, sr, ss, st, cQ, su int64
	var sv, gg, gh, gi, gj, sw, sx, sy, sz, sA, sB, gk, sC, sD, sE, sF int64
	var sG, gl, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU int64
	var sV, sW, sX, gm, gn, gp, sY, sZ, s0, s1, s2, s3, s4, gq, s5, s6 int64
	var cR, s7, s8, bI, gr, s9, ta, cS, tb, tc, gs, gt, td, te, cT, tf int64
	var tg, th, cU, ti, tj, tk, tl, tm, tn, to int64
	var tp, tq, gu, gv, gw, gx, cV, gy, cW, gz, gA, gB, cX, gC, gD, gE float64
	var gF, tr, gG, gH, gI, gJ, cY, gK, gL, gM, gN, cZ, ts, gO, gP, gQ float64
	var gR, c0, gS, gT, gU, gV, c1, tt, gW, U, tu, gX, gY, gZ, g0, c2 float64
	var g1, tv, c3, tw, tx, ba, g2, g3, g4, g5, c4, ty, g6, g7, g8, g9 float64
	var tz, W, tA, c5, aT, tB, ha, tC, tD, tE, tF, av, hb, c6, ak, a4 float64
	var tG, tH, tI, bb, hc, hd, tJ, tK, tL, tM, tN, tO, al, tP, aU, tQ float64
	var tR, he, hf, tS, tT, hg, hh, hi, hj, c7, hk, hl, hm, hn, c8, tU float64
	var tV, tW, ho, tX, hp, hq, hr, hs, ht, c9, hu, hv, hw, hx, da, hy float64
	var hz, hA, hB, db float64
	_, _, _, _, _, _, _, _, _ = ic, id, jm, jn, jD, jF, jW, lm, lv
	P = 0
	hC = m.G0
	b = hC - 6912
	m.G0 = b
	dc = -1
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
	dd = P
a5:
	if dc == 1 {
		d = aw
		e = bc
		c = bd
		f = be
		dD = dd
		goto ak
	}
	if 33030144 <= uint32(b+4704) {
		goto al
	}
	hD = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(hD-(b+4704)) < 131073 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = be
	Fn390(m, b+4704)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
al:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = be
	de = int32(*(*uint8)(unsafe.Add(a, _consts[243])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[127]))))
	bJ = de * 12
	bf = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[128])))
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[129])))
	if uint32(hF) <= uint32(bf) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[128]))) = bf + df
	hG = *(*int32)(unsafe.Add(a, _consts[130]))
	hH = 37
	*(*uint8)(unsafe.Add(a, uint32(hG+int32(uint32(bf)>>4)))) = uint8(hH)
	x = bf
a7:
	hJ = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(hJ+x))) = l1
	bg = x + 32
	dg = 0
a8:
	dh = 0
	hK = *(*int32)(unsafe.Add(a, _consts[71]))
	di = hK + bg
	*(*uint8)(unsafe.Add(a, uint32(di+-16))) = uint8(dh)
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(di+-24))) = eA
	hL = *(*int32)(unsafe.Add(a, _consts[71]))
	dj = hL + bg
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(dj+-8))) = eA
	dk = dg + 2
	if 2 != dk {
		bg = bg + 32
		dg = dk
		goto a8
	}
	hM = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(hM+x)+4)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[71]))
	E = Q + x
	tp = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = tp
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+32)) = uint8(eB)
	if uint32(base.I32_wrap_i64(eB)) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	hN = 0
	dl = *(*int32)(unsafe.Add(a, _consts[74]))
	if dl == hN {
		goto p
	}
	if uint32(x) < uint32(dl) {
		goto a9
	}
	hO = *(*int32)(unsafe.Add(a, _consts[75]))
	dm = int32(uint32(x) >> 5)
	dn = hO + dm&134217472 + dm&224
	mc = *(*int64)(unsafe.Add(a, uint32(dn)))
	md = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	if mc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(md^-1) == 0 {
		goto p
	}
a9:
	hP = *(*int32)(unsafe.Add(a, _consts[76]))
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(hP+int32(uint32(x)>>9)))) = uint8(hQ)
p:
	tq = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = tq
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(eC)
	if uint32(base.I32_wrap_i64(eC)) < 3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	hR = 0
	do = *(*int32)(unsafe.Add(a, _consts[74]))
	if do == hR {
		goto q
	}
	if uint32(x) < uint32(do) {
		goto ba
	}
	hS = *(*int32)(unsafe.Add(a, _consts[75]))
	dp = int32(uint32(x) >> 5)
	dq = hS + dp&134217472 + dp&224
	me = *(*int64)(unsafe.Add(a, uint32(dq)))
	mf = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	if me&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(mf^-1) == 0 {
		goto q
	}
ba:
	hT = *(*int32)(unsafe.Add(a, _consts[76]))
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(hT+int32(uint32(x)>>9)))) = uint8(hU)
q:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(eD+-1) {
		goto bb
	}
	gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	gv = float64(0)
	if base.F64_gt(gu, gv)|base.F64_lt(gu, gv) == 1 {
		goto am
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
an:
	m.G0 = b + 6912
	return
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = to
	goto an
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 0
	goto ap
bc:
	tl = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = tm
	goto ap
a:
	lS = int32(m.ExcTag)
	tk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if lS == 0 {
		goto bd
	}
	m.ExcPending = 1
be:
	return
ak:
	if dD != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[79]))
	dE = Fn1738(m, ii, 6)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[71]))
	dF = dE + ik
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(dF))) = ij + 235
	*(*int64)(unsafe.Add(a, uint32(d))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	gF = base.F64_convert_i32_u(dE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = gF
	il = 2
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[243])))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG<<1)+uint32(_consts[127]))))
	bQ = dG * 12
	bj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[128])))
	im = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[129])))
	if uint32(im) <= uint32(bj) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[128]))) = bj + dH
	in = *(*int32)(unsafe.Add(a, _consts[130]))
	io = 7
	*(*uint8)(unsafe.Add(a, uint32(in+int32(uint32(bj)>>4)))) = uint8(io)
	bk = bj
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(bk)
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[71]))
	bl = ir + bk
	*(*uint16)(unsafe.Add(a, uint32(bl)+2)) = uint16(il)
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(iq)
	*(*int64)(unsafe.Add(a, uint32(bl)+4)) = 65536
	dI = bk + 16
	dJ = 2147483647
	if uint32(dI) < uint32(dJ) {
		goto bi
	}
	dK = dJ
bj:
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dK
	tr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	bm = c + base.I32_trunc_sat_f64_u(tr)
	is = 6
	*(*uint8)(unsafe.Add(a, uint32(bm)+16)) = uint8(is)
	*(*float64)(unsafe.Add(a, uint32(bm)+24)) = gF
	it = 1
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(it)
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	if dL != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	iu = 0
	iv = m.G0
	ap = iv - 32
	m.G0 = ap
	iw = *(*int32)(unsafe.Add(a, _consts[71]))
	a6 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[245])))
	bR = Fn1828(m, a6, a6)
	a = m.M
	dM = a6 << 3
	if dM == iu {
		goto bl
	}
	bS = *(*int32)(unsafe.Add(a, _consts[71]))
	ix = *(*int32)(unsafe.Add(a, uint32(bS+bR)+4))
	base.MemoryCopy(m, bS+ix, bS+97592, dM)
bl:
	if a6 < 1 {
		goto bm
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[71]))
	bT = 97592
	bU = iy
	bV = iz
bn:
	eK = *(*int64)(unsafe.Add(a, uint32(bV+bT)))
	if eK&-8796093022208 != -1618481116086272 {
		dN = bV
		goto bo
	}
	iA = Fn1837(m, base.I32_wrap_i64(eK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ap)+16)) = base.F64_convert_i32_u(iA)
	eL = 72
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = eL
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = eL
	mm = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(ap))) = mm
	Fn1834(m, bR, bU, ap)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, _consts[71]))
	dN = iB
bo:
	dO = bU + 1
	if a6 != dO {
		bT = bT + 8
		bU = dO
		bV = dN
		goto bn
	}
bm:
	m.G0 = ap + 32
	eM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = eM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eM
	Fn721(m, b+4312, b+2576, 1059888, b+2560)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
bp:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eO
	Fn1867(m, b+4688, b+2544, 97544, 1059960)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if iE != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	Fn1758(m, 42, 67216)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto ao
a6:
	hI = Fn1760(m, df, 37)
	a = m.M
	x = hI
	goto a7
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = 37
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	gy = base.F64_convert_i32_u(bL)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = gy
	dr = Q + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+1648)))
	cW = *(*float64)(unsafe.Add(a, uint32(dr)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = base.I64_extend_i32_u(bM) & 255
	ax = b + 4696
	if 1 < uint32((bM+-1)&255) {
		goto br
	}
	gz = float64(0)
	if base.F64_gt(cW, gz)|base.F64_lt(cW, gz) == 1 {
		goto i
	}
bs:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	gC = base.F64_convert_i32_u(ds)
	dt = ds
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = gC
	du = Q + dt
	h1 = 2
	*(*uint8)(unsafe.Add(a, uint32(du)+1648)) = uint8(h1)
	*(*int64)(unsafe.Add(a, uint32(du)+1640)) = 4607182418800017408
	h2 = *(*int32)(unsafe.Add(a, _consts[248]))
	if h2 != 0 {
		gD = float64(57232)
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	h3 = Fn645(m)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	gD = base.F64_convert_i32_u(h3)
bu:
	eE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = eE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = gD
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = eF
	eG = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eE
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eF
	Fn807(m, b+4672, b+2656, b+2640, 597382131)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[248]))
	if h6 != 0 {
		gE = float64(57232)
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	h7 = Fn645(m)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	gE = base.F64_convert_i32_u(h7)
bv:
	eH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = eH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = gE
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = eI
	eJ = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = eJ
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eH
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bE
	Fn810(m, b+4344, b+2624, b+2608, b+2592, 597382131)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = 0
	dv = *(*int32)(unsafe.Add(a, _consts[249]))
	dw = dv + 1
	*(*int32)(unsafe.Add(a, _consts[249])) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = ia
	ib = *(*int32)(unsafe.Add(a, _consts[250]))
	if dv < ib {
		dA = dw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	ic = 0
	dx = *(*int32)(unsafe.Add(a, _consts[249]))
	bO = *(*int32)(unsafe.Add(a, _consts[250]))
	if dx <= bO {
		dy = bO
		goto bw
	}
	bP = bO
bx:
	if bP != 0 {
		goto by
	}
	a5 = 8
bz:
	if a5 < dx {
		bP = a5
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[250])) = a5
	dy = a5
bw:
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[251]))
	dz = Fn386(m, ie, dy*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[251])) = dz
	if dz != 0 {
		goto bA
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if eD == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	mg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mh
	bK = b + 2688
	cz = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	if cz != 1 {
		goto bB
	}
	gw = *(*float64)(unsafe.Add(a, uint32(bK)))
	gx = float64(0)
	bh = base.F64_gt(gw, gx) | base.F64_lt(gw, gx)
s:
	if bh == 0 {
		goto i
	}
	goto am
bB:
	cV = *(*float64)(unsafe.Add(a, uint32(bK)))
	if cz&-129 == 67 {
		hV = 0
		hW = *(*int32)(unsafe.Add(a, _consts[71]))
		hX = *(*int32)(unsafe.Add(a, uint32(hW+base.I32_trunc_sat_f64_u(cV))))
		bh = base.B2i32(hX != hV)
		goto s
	}
	if cz == 4 {
		bh = base.F64_ne(cV, float64(0))
		goto s
	}
	bh = base.B2i32(base.I32_trunc_sat_f64_u(cV) != 0)
	goto s
br:
	if bM&255 == 0 {
		gC = gy
		dt = bL
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = x
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = mj
	bN = b + 2672
	cA = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	if cA != 1 {
		goto bC
	}
	gA = *(*float64)(unsafe.Add(a, uint32(bN)))
	gB = float64(0)
	bi = base.F64_gt(gA, gB) | base.F64_lt(gA, gB)
t:
	if bi != 0 {
		goto i
	}
	goto bs
bC:
	cX = *(*float64)(unsafe.Add(a, uint32(bN)))
	if cA&-129 == 67 {
		hY = 0
		hZ = *(*int32)(unsafe.Add(a, _consts[71]))
		h0 = *(*int32)(unsafe.Add(a, uint32(hZ+base.I32_trunc_sat_f64_u(cX))))
		bi = base.B2i32(h0 != hY)
		goto t
	}
	if cA == 4 {
		bi = base.F64_ne(cX, float64(0))
		goto t
	}
	bi = base.B2i32(base.I32_trunc_sat_f64_u(cX) != 0)
	goto t
aq:
	ih = *(*int32)(unsafe.Add(a, _consts[251]))
	dB = ih + dA*164 + -164
	dC = b + 2708
	if dC == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	d = ax
	e = E
	c = Q
	f = x
	dD = 0
	goto ak
bA:
	ig = *(*int32)(unsafe.Add(a, _consts[249]))
	dA = ig
	goto aq
by:
	a5 = bP << 1
	goto bz
bD:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = 37
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = base.F64_convert_i32_u(eu)
	ev = c + eu
	lx = 2
	*(*uint8)(unsafe.Add(a, uint32(ev)+1648)) = uint8(lx)
	*(*int64)(unsafe.Add(a, uint32(ev)+1640)) = 0
	ly = *(*int32)(unsafe.Add(a, _consts[248]))
	if ly != 0 {
		hp = float64(57232)
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	lz = Fn645(m)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	hp = base.F64_convert_i32_u(lz)
bE:
	gm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = gm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = hp
	gn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gn
	gp = 4681430789756289024
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s0
	Fn810(m, b+2760, b+144, b+128, b+112, 597382131)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	if lC != 1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b))) = s2
	Fn1756(m, b)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto ao
b:
	lv = 0
	lw = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = lw + -1
	ab = G
	ac = g
	ad = H
	ae = I
	af = J
	ag = K
	ah = L
	ai = N
	aj = O
	goto u
j:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	aA = base.I32_wrap_i64(fp)
	b8 = aA & -129
	tv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	d0 = base.I32_trunc_sat_f64_u(tv)
	V = c + d0
	c3 = base.F64_convert_i32_u(d0)
	Y = s
bG:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = nI
	jF = base.B2i32(aA != 72)
	if aA != 72 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 1
	jG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(jG)
bI:
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if nN != 1 {
		goto ar
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if nO != 1 {
		goto ar
	}
	tw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	tx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if base.F64_lt(tw, tx) != 0 {
		goto as
	}
	n = Y
v:
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = oq
	jW = base.B2i32(bF&4294967295 != 72)
	if bF&4294967295 != 72 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 1
	jX = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(jX)
bK:
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if fx != 1 {
		goto bL
	}
	if fw != 1 {
		goto d
	}
	if base.F64_ne(g6, g7) != 0 {
		goto d
	}
e:
	if bF&4294967295 != 72 {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 1
	j3 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_convert_i32_u(j3)
	cb = b + 4584
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = 1
	tz = *(*float64)(unsafe.Add(a, uint32(cb)))
	W = base.F64_add(tz, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = W
	if fp&4294967295 != 72 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 1
	j6 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_convert_i32_u(j6)
	cc = b + 4568
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	tA = *(*float64)(unsafe.Add(a, uint32(cc)))
	c5 = base.F64_add(tA, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = c5
	if base.F64_ge(W, float64(1)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	if base.F64_ge(c5, float64(0)) == 0 {
		q = o
		r = p
		ak = W
		goto c
	}
	R = o
	aC = p
	aT = c5
bO:
	if ay != 72 {
		goto bP
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto bQ
	}
	aX = aC
	aD = base.I32_trunc_sat_f64_u(W)
bR:
	if 2147483646 < uint32(aD) {
		goto av
	}
	if base.F64_ne(W, base.F64_convert_i32_u(aD)) != 0 {
		goto av
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(j9) <= uint32(aD) {
		goto w
	}
	ka = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(ka) <= uint32(aD) {
		goto w
	}
	kb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(c+kb+aD<<3)))
	if aM == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(aM) {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aM
x:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fD
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = pb
	if base.I32_wrap_i64(fD) != 0 {
		goto bT
	}
	fE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fE
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fE
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pc
	Fn1040(m, b+3656, b+1424, aD)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = pe
bT:
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pg
	F = aX
y:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = pi
	if aA != 72 {
		goto bU
	}
	if base.F64_gt(aT, float64(-1)) == 0 {
		goto aw
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) == 0 {
		goto aw
	}
	as = R
	aE = base.I32_trunc_sat_f64_u(aT)
bV:
	if 2147483646 < uint32(aE) {
		goto ax
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(aE)) != 0 {
		goto ax
	}
	kg = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(kg) <= uint32(aE) {
		goto k
	}
	kh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(kh) <= uint32(aE) {
		goto k
	}
	ki = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(c+ki+aE<<3)))
	if aN == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(aN) {
		goto bW
	}
	Z = as
	au = 1
	av = base.F64_reinterpret_i64(aN)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = av
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if fG != 1 {
		goto bX
	}
	if au != 1 {
		goto g
	}
	if base.F64_ne(hb, av) != 0 {
		goto g
	}
	q = Z
	r = F
	ak = W
c:
	B = k
	S = l
	a4 = ak
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 4607182418800017408
	fH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = fH
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if pF != fH {
		goto bZ
	}
	tG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	if base.F64_ge(tG, float64(1)) != 0 {
		goto ay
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
bf:
	jD = 0
	jE = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = jE + -1
	fn = *(*int64)(unsafe.Add(a, _consts[256]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fn
	fo = *(*int64)(unsafe.Add(a, _consts[257]))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = 1
	ab = h
	ac = g
	ad = i
	ae = k
	af = l
	ag = o
	ah = p
	ai = s
	aj = v
	goto u
bg:
	ip = Fn1760(m, dH, 7)
	a = m.M
	bk = ip
	goto bh
bi:
	dK = dI
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(bm)+6)) = uint16(dL)
	goto bp
bq:
	eP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eP
	eQ = 4681439585849311232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eP
	Fn529(m, b+4296, b+2528, 94184, b+2512, 1207920, 1)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mv
	Fn1867(m, b+4264, b+2496, 97544, 1060032)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = eS
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = eT
	eU = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eT
	Fn809(m, b+4600, b+2480, b+2464)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = cB
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = mw
	if 1 < uint64(cB+-1) {
		goto b0
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	gH = float64(0)
	if base.F64_gt(gG, gH)|base.F64_lt(gG, gH) == 1 {
		goto az
	}
z:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = cD
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = mB
	if 1 < uint64(cD+-1) {
		goto b1
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	gL = float64(0)
	if base.F64_gt(gK, gL)|base.F64_lt(gK, gL) == 1 {
		goto aA
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = mP
	Fn1867(m, b+4152, b+2304, 97544, 1060248)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e3
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = mR
	Fn1170(m, b+4552, b+2288, b+2272)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	e4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = e4
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e4
	Fn1160(m, b+4536, b+2256, b+2240)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = e6
	e7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e6
	Fn1160(m, b+4520, b+2224, b+2208)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	if 1 < uint64(e8+-1) {
		goto b2
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	gP = float64(0)
	if base.F64_gt(gO, gP)|base.F64_lt(gO, gP) == 1 {
		goto aB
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
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = mA
	Fn1867(m, b+4232, b+2432, 6264, 1207992)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = eV
	goto z
b0:
	if cB == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = my
	bW = b + 2448
	cC = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	if cC != 1 {
		goto b3
	}
	gI = *(*float64)(unsafe.Add(a, uint32(bW)))
	gJ = float64(0)
	bn = base.F64_gt(gI, gJ) | base.F64_lt(gI, gJ)
B:
	if bn == 0 {
		goto z
	}
	goto az
b3:
	cY = *(*float64)(unsafe.Add(a, uint32(bW)))
	if cC&-129 == 67 {
		iJ = 0
		iK = *(*int32)(unsafe.Add(a, _consts[71]))
		iL = *(*int32)(unsafe.Add(a, uint32(iK+base.I32_trunc_sat_f64_u(cY))))
		bn = base.B2i32(iL != iJ)
		goto B
	}
	if cC == 4 {
		bn = base.F64_ne(cY, float64(0))
		goto B
	}
	bn = base.B2i32(base.I32_trunc_sat_f64_u(cY) != 0)
	goto B
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = mF
	Fn1867(m, b+4584, b+2400, 97544, 1060104)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	iR = 2
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[243])))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[127]))))
	bY = dP * 12
	bp = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[128])))
	iS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[129])))
	if uint32(iS) <= uint32(bp) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[128]))) = bp + dQ
	iT = *(*int32)(unsafe.Add(a, _consts[130]))
	iU = 7
	*(*uint8)(unsafe.Add(a, uint32(iT+int32(uint32(bp)>>4)))) = uint8(iU)
	bq = bp
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_convert_i32_u(bq)
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[71]))
	br = iX + bq
	*(*uint16)(unsafe.Add(a, uint32(br)+2)) = uint16(iR)
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(iW)
	*(*int64)(unsafe.Add(a, uint32(br)+4)) = 65536
	dR = bq + 16
	dS = 2147483647
	if uint32(dR) < uint32(dS) {
		goto b6
	}
	dT = dS
b7:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = dT
	ts = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	bs = c + base.I32_trunc_sat_f64_u(ts)
	iY = 195
	*(*uint8)(unsafe.Add(a, uint32(bs)+16)) = uint8(iY)
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = 4681439585849311232
	iZ = 1
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(iZ)
	dU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	if dU != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	i0 = 0
	i1 = m.G0
	aq = i1 - 32
	m.G0 = aq
	i2 = *(*int32)(unsafe.Add(a, _consts[71]))
	a7 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[259])))
	bZ = Fn1828(m, a7, a7)
	a = m.M
	dV = a7 << 3
	if dV == i0 {
		goto b9
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[71]))
	i3 = *(*int32)(unsafe.Add(a, uint32(b0+bZ)+4))
	base.MemoryCopy(m, b0+i3, b0+97616, dV)
b9:
	if a7 < 1 {
		goto ca
	}
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[71]))
	b1 = 97616
	b2 = i4
	b3 = i5
cb:
	eX = *(*int64)(unsafe.Add(a, uint32(b3+b1)))
	if eX&-8796093022208 != -1618481116086272 {
		dW = b3
		goto cc
	}
	i6 = Fn1837(m, base.I32_wrap_i64(eX))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aq)+16)) = base.F64_convert_i32_u(i6)
	eY = 72
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = eY
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = eY
	mG = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(aq))) = mG
	Fn1834(m, bZ, b2, aq)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[71]))
	dW = i7
cc:
	dX = b2 + 1
	if a7 != dX {
		b1 = b1 + 8
		b2 = dX
		b3 = dW
		goto cb
	}
ca:
	m.G0 = aq + 32
	eZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = eZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.F64_convert_i32_u(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eZ
	Fn721(m, b+4200, b+2384, 1060176, b+2368)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
cd:
	e0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = e0
	e1 = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e0
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = mN
	Fn808(m, b+4168, b+2352, b+2336, b+2320)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto A
b1:
	if cD == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = mD
	bX = b + 2416
	cE = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	if cE != 1 {
		goto ce
	}
	gM = *(*float64)(unsafe.Add(a, uint32(bX)))
	gN = float64(0)
	bo = base.F64_gt(gM, gN) | base.F64_lt(gM, gN)
C:
	if bo == 0 {
		goto A
	}
	goto aA
ce:
	cZ = *(*float64)(unsafe.Add(a, uint32(bX)))
	if cE&-129 == 67 {
		iN = 0
		iO = *(*int32)(unsafe.Add(a, _consts[71]))
		iP = *(*int32)(unsafe.Add(a, uint32(iO+base.I32_trunc_sat_f64_u(cZ))))
		bo = base.B2i32(iP != iN)
		goto C
	}
	if cE == 4 {
		bo = base.F64_ne(cZ, float64(0))
		goto C
	}
	bo = base.B2i32(base.I32_trunc_sat_f64_u(cZ) != 0)
	goto C
b4:
	iV = Fn1760(m, dQ, 7)
	a = m.M
	bq = iV
	goto b5
b6:
	dT = dR
	goto b7
b8:
	*(*uint16)(unsafe.Add(a, uint32(bs)+6)) = uint16(dU)
	goto cd
aB:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	if 1 < uint64(e9+-1) {
		goto cf
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	gT = float64(0)
	if base.F64_gt(gS, gT)|base.F64_lt(gS, gT) == 1 {
		goto aC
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
b2:
	if e8 == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mX
	b4 = b + 2192
	cF = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	if cF != 1 {
		goto cg
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b4)))
	gR = float64(0)
	bt = base.F64_gt(gQ, gR) | base.F64_lt(gQ, gR)
D:
	if bt == 0 {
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
	goto aB
cg:
	c0 = *(*float64)(unsafe.Add(a, uint32(b4)))
	if cF&-129 == 67 {
		je = 0
		jf = *(*int32)(unsafe.Add(a, _consts[71]))
		jg = *(*int32)(unsafe.Add(a, uint32(jf+base.I32_trunc_sat_f64_u(c0))))
		bt = base.B2i32(jg != je)
		goto D
	}
	if cF == 4 {
		bt = base.F64_ne(c0, float64(0))
		goto D
	}
	bt = base.B2i32(base.I32_trunc_sat_f64_u(c0) != 0)
	goto D
aC:
	fa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = fa
	fb = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fa
	Fn1186(m, b+4504, b+2160, b+2144)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = fc
	fd = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fc
	Fn1186(m, b+4488, b+2128, b+2112)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = cH
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = cH
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	tt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	dY = base.I32_trunc_sat_f64_u(tt)
	am = c + dY
	gW = base.F64_convert_i32_u(dY)
	ay = base.I32_wrap_i64(bF)
	jm = base.B2i32(ay != 72)
	jn = base.B2i32(ay&-129 != 67)
	X = v
	ff = cH
	U = float64(0)
ch:
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = m5
	if ay != 72 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = 1
	jo = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(jo)
cj:
	if ff != 1 {
		goto aD
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if na != 1 {
		goto aD
	}
	tu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if base.F64_lt(U, tu) == 0 {
		j = X
		goto j
	}
ck:
	if ay != 72 {
		goto cl
	}
	if base.F64_gt(U, float64(-1)) == 0 {
		goto aE
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto aE
	}
	aV = X
	az = base.I32_trunc_sat_f64_u(U)
cm:
	if 2147483646 < uint32(az) {
		goto aF
	}
	if base.F64_ne(U, base.F64_convert_i32_u(az)) != 0 {
		goto aF
	}
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(js) <= uint32(az) {
		goto E
	}
	jt = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(jt) <= uint32(az) {
		goto E
	}
	ju = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(c+ju+az<<3)))
	if aK == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(aK) {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = aK
F:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fh
	nx = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = nx
	if base.I32_wrap_i64(fh) != 0 {
		goto co
	}
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fi
	*(*float64)(unsafe.Add(a, uint32(b)+4024)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fi
	ny = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ny
	Fn1040(m, b+4040, b+1952, az)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = nA
co:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = nC
	ar = aV
G:
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = fj
	fk = 4681439585849311232
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fj
	Fn1187(m, b+3960, b+1936, b+1920)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	if 1 < uint64(fl+-1) {
		goto cp
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+3960))
	gY = float64(0)
	if base.F64_gt(gX, gY)|base.F64_lt(gX, gY) == 1 {
		j = ar
		goto j
	}
aG:
	fm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = fm
	g1 = base.F64_add(U, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = g1
	X = ar
	ff = fm
	U = g1
	goto ch
cf:
	if e9 == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mZ
	b5 = b + 2176
	cG = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	if cG != 1 {
		goto cq
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b5)))
	gV = float64(0)
	bu = base.F64_gt(gU, gV) | base.F64_lt(gU, gV)
H:
	if bu == 0 {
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
	goto aC
cq:
	c1 = *(*float64)(unsafe.Add(a, uint32(b5)))
	if cG&-129 == 67 {
		jh = 0
		ji = *(*int32)(unsafe.Add(a, _consts[71]))
		jj = *(*int32)(unsafe.Add(a, uint32(ji+base.I32_trunc_sat_f64_u(c1))))
		bu = base.B2i32(jj != jh)
		goto H
	}
	if cG == 4 {
		bu = base.F64_ne(c1, float64(0))
		goto H
	}
	bu = base.B2i32(base.I32_trunc_sat_f64_u(c1) != 0)
	goto H
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = m7
	Fn1167(m, b+4072, b+2096)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = m9
	goto cj
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ne
	jq = Fn1862(m, b+2080, b+2064)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if jq != -1 {
		j = X
		goto j
	}
	goto ck
E:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = fg
	goto F
cl:
	if ay&-129 != 67 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = no
	Fn584(m, b+3992, b+2016, b+2000)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = nq
	ar = X
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(U, float64(0)) != 0 {
		goto cs
	}
	b6 = 0
ct:
	aV = b6
	az = b6
	goto cm
cs:
	b6 = -1
	goto ct
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ni
	Fn1160(m, b+4008, b+1984, b+1968)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = nk
	ar = aV
	goto G
cn:
	if aK&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aV
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
		dZ = b + 4056
		*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4056)) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto F
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nu
	Fn1160(m, b+3976, b+2048, b+2032)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = nw
	ar = X
	goto G
cp:
	if fl == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = nG
	b7 = b + 1904
	cI = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	if cI != 1 {
		goto cu
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b7)))
	g0 = float64(0)
	bv = base.F64_gt(gZ, g0) | base.F64_lt(gZ, g0)
I:
	if bv != 0 {
		j = ar
		goto j
	}
	goto aG
cu:
	c2 = *(*float64)(unsafe.Add(a, uint32(b7)))
	if cI&-129 == 67 {
		jA = 0
		jB = *(*int32)(unsafe.Add(a, _consts[71]))
		jC = *(*int32)(unsafe.Add(a, uint32(jB+base.I32_trunc_sat_f64_u(c2))))
		bv = base.B2i32(jC != jA)
		goto I
	}
	if cI == 4 {
		bv = base.F64_ne(c2, float64(0))
		goto I
	}
	bv = base.B2i32(base.I32_trunc_sat_f64_u(c2) != 0)
	goto I
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = nK
	Fn1167(m, b+3928, b+1888)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = nM
	goto bI
as:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if aA != 72 {
		goto cv
	}
	if cJ != 1 {
		goto J
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if base.F64_gt(ba, float64(-1)) == 0 {
		goto aH
	}
	if base.F64_lt(ba, float64(4.294967296e+09)) == 0 {
		goto aH
	}
	aW = Y
	aB = base.I32_trunc_sat_f64_u(ba)
cw:
	if 2147483646 < uint32(aB) {
		goto aI
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(aB)) != 0 {
		goto aI
	}
	jK = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(jK) <= uint32(aB) {
		goto K
	}
	jL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(jL) <= uint32(aB) {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(c+jM+aB<<3)))
	if aL == 0 {
		goto K
	}
	if 18444492273895866367 < uint64(aL) {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aL
L:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fr
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ob
	if base.I32_wrap_i64(fr) != 0 {
		goto cy
	}
	fs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = fs
	*(*float64)(unsafe.Add(a, uint32(b)+3880)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fs
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oc
	Fn1040(m, b+3896, b+1744, aB)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = oe
cy:
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = og
	an = aW
	bw = 1
M:
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ft
	fu = 4681439585849311232
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ft
	Fn1187(m, b+3816, b+1728, b+1712)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	if 1 < uint64(fv+-1) {
		goto cz
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+3816))
	g3 = float64(0)
	if base.F64_gt(g2, g3)|base.F64_lt(g2, g3) == 1 {
		n = an
		goto v
	}
aJ:
	if bw != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = om
	Fn489(m, b+3784, b+160)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = oo
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	ty = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(ty, float64(1))
	Y = an
	goto bG
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nS
	jI = Fn1862(m, b+1872, b+1856)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != -1 {
		n = Y
		goto v
	}
	goto as
K:
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fq
	goto L
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = n8
	Fn1160(m, b+3832, b+1808, b+1792)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = oa
	an = Y
	bw = base.B2i32(base.I32_wrap_i64(cJ) == 1)
	goto M
cv:
	if b8 != 67 {
		goto J
	}
	if cJ != 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = n2
	Fn584(m, b+3848, b+1840, b+1824)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = n4
	an = Y
	bw = 1
	goto M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(ba, float64(0)) != 0 {
		goto cB
	}
	b9 = 0
cC:
	aW = b9
	aB = b9
	goto cw
cB:
	b9 = -1
	goto cC
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = nW
	Fn1160(m, b+3864, b+1776, b+1760)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = nY
	an = aW
	bw = 1
	goto M
cx:
	if aL&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = aW
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
		d1 = b + 3912
		*(*int64)(unsafe.Add(a, uint32(d1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3912)) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto L
cz:
	if fv == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ok
	ca = b + 1696
	cK = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	if cK != 1 {
		goto cD
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(ca)))
	g5 = float64(0)
	bx = base.F64_gt(g4, g5) | base.F64_lt(g4, g5)
N:
	if bx != 0 {
		n = an
		goto v
	}
	goto aJ
cD:
	c4 = *(*float64)(unsafe.Add(a, uint32(ca)))
	if cK&-129 == 67 {
		jS = 0
		jT = *(*int32)(unsafe.Add(a, _consts[71]))
		jU = *(*int32)(unsafe.Add(a, uint32(jT+base.I32_trunc_sat_f64_u(c4))))
		bx = base.B2i32(jU != jS)
		goto N
	}
	if cK == 4 {
		bx = base.F64_ne(c4, float64(0))
		goto N
	}
	bx = base.B2i32(base.I32_trunc_sat_f64_u(c4) != 0)
	goto N
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = os
	Fn1167(m, b+3768, b+1680)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ou
	goto bK
d:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = oA
	if aA != 72 {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.F64_convert_i32_u(j0)
cF:
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if fz != 1 {
		goto cG
	}
	if fy != 1 {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.F64_eq(g8, g9) != 0 {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
bL:
	d2 = base.I32_wrap_i64(fw)
	d3 = base.I32_wrap_i64(fx)
	if d3&-129 != 67 {
		goto cH
	}
	if d2&-129 == 67 {
		goto cI
	}
cH:
	if d3 != d2 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(g6) != base.I32_trunc_sat_f64_u(g7) {
		goto d
	}
	goto e
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oy
	jZ = Fn1850(m, b+1664, b+1648)
	a = m.M
	if jZ != 0 {
		goto e
	}
	goto d
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oC
	Fn1167(m, b+3752, b+1632)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = oE
	goto cF
cG:
	d4 = base.I32_wrap_i64(fy)
	d5 = base.I32_wrap_i64(fz)
	if d5&-129 != 67 {
		goto cJ
	}
	if d4&-129 == 67 {
		goto cK
	}
cJ:
	if d5 != d4 {
		q = o
		r = p
		ak = U
		goto c
	}
	if base.I32_trunc_sat_f64_u(g8) == base.I32_trunc_sat_f64_u(g9) {
		goto e
	}
	q = o
	r = p
	ak = U
	goto c
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oI
	j2 = Fn1850(m, b+1616, b+1600)
	a = m.M
	if j2 == 0 {
		q = o
		r = p
		ak = U
		goto c
	}
	goto e
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = oK
	Fn1167(m, b+3736, b+1584)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = fA
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = oL
	if fA == 1 {
		cb = b + 4584
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oN
	Fn489(m, b+3720, b+1568)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cb = b + 3720
	goto at
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = oP
	Fn1167(m, b+3704, b+1552)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fB
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = oQ
	if fB == 1 {
		cc = b + 4568
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = oS
	Fn489(m, b+3688, b+1536)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	cc = b + 3688
	goto au
cL:
	q = Z
	r = F
	ak = W
	goto c
w:
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = fC
	goto x
bP:
	if ay&-129 != 67 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = o2
	Fn584(m, b+3608, b+1488, b+1472)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = o4
	F = aC
	goto y
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(W, float64(0)) != 0 {
		goto cN
	}
	cd = 0
cO:
	aX = cd
	aD = cd
	goto bR
cN:
	cd = -1
	goto cO
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oW
	Fn1160(m, b+3624, b+1456, b+1440)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = oY
	F = aX
	goto y
bS:
	if aM&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = aX
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
		d6 = b + 3672
		*(*int64)(unsafe.Add(a, uint32(d6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3672)) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto x
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o8
	Fn1160(m, b+3592, b+1520, b+1504)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pa
	F = aC
	goto y
bU:
	if b8 != 67 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pu
	Fn584(m, b+3512, b+1376, b+1360)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	tE = *(*float64)(unsafe.Add(a, uint32(b)+3512))
	Z = R
	au = pv
	av = tE
	goto f
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(aT, float64(0)) != 0 {
		goto cQ
	}
	ce = 0
cR:
	as = ce
	aE = ce
	goto bV
cQ:
	ce = -1
	goto cR
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pp
	Fn1160(m, b+3528, b+1344, b+1328)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	tD = *(*float64)(unsafe.Add(a, uint32(b)+3528))
	Z = as
	au = pq
	av = tD
	goto f
k:
	fF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fF
	*(*float64)(unsafe.Add(a, uint32(b)+3544)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fF
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pk
	Fn1040(m, b+3560, b+1312, aE)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	tC = *(*float64)(unsafe.Add(a, uint32(b)+3560))
	Z = as
	au = pl
	av = tC
	goto f
bW:
	if aN&4398046511104 == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	d7 = b + 3576
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(d7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	tB = *(*float64)(unsafe.Add(a, uint32(b)+3576))
	cL = pj
	ha = tB
cT:
	if base.I32_wrap_i64(cL) != 0 {
		Z = as
		au = cL
		av = ha
		goto f
	}
	goto k
cS:
	cL = int64(uint64(aN)>>43) & 255
	ha = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto cT
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pz
	Fn1160(m, b+3496, b+1408, b+1392)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	tF = *(*float64)(unsafe.Add(a, uint32(b)+3496))
	Z = R
	au = pA
	av = tF
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	c6 = base.F64_add(aT, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = c6
	if base.F64_ge(c6, float64(0)) != 0 {
		R = Z
		aC = F
		aT = c6
		goto bO
	}
	goto cL
bX:
	d8 = base.I32_wrap_i64(au)
	d9 = base.I32_wrap_i64(fG)
	if d9&-129 != 67 {
		goto cU
	}
	if d8&-129 == 67 {
		goto cV
	}
cU:
	if d9 != d8 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(hb) != base.I32_trunc_sat_f64_u(av) {
		goto g
	}
	q = Z
	r = F
	ak = W
	goto c
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pE
	kn = Fn1850(m, b+1296, b+1280)
	a = m.M
	if kn != 0 {
		q = Z
		r = F
		ak = W
		goto c
	}
	goto g
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = 0
	fI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = fI
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if pK != fI {
		goto cW
	}
	tH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if base.F64_ge(tH, float64(0)) != 0 {
		goto aK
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
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pJ
	ko = Fn1862(m, b+1264, b+1248)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if 0 < ko {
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
	goto ay
aK:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if ea != 72 {
		goto cX
	}
	if base.F64_gt(a4, float64(-1)) == 0 {
		goto aL
	}
	if base.F64_lt(a4, float64(4.294967296e+09)) == 0 {
		goto aL
	}
	aF = base.I32_trunc_sat_f64_u(a4)
	aY = S
cY:
	if 2147483646 < uint32(aF) {
		goto aM
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(aF)) != 0 {
		goto aM
	}
	tI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	eb = base.I32_trunc_sat_f64_u(tI)
	cg = c + eb
	ks = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(ks) <= uint32(aF) {
		goto O
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if uint32(kt) <= uint32(aF) {
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(c+ku+aF<<3)))
	if aO == 0 {
		goto O
	}
	if 18444492273895866367 < uint64(aO) {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aO
P:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = fK
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = p7
	if base.I32_wrap_i64(fK) != 0 {
		goto c0
	}
	fL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3448)) = base.F64_convert_i32_u(eb)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fL
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p8
	Fn1040(m, b+3464, b+1104, aF)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = qa
c0:
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = qc
	t = aY
Q:
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = qe
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if aA != 72 {
		goto c1
	}
	if cM != 1 {
		goto R
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if base.F64_gt(bb, float64(-1)) == 0 {
		goto aN
	}
	if base.F64_lt(bb, float64(4.294967296e+09)) == 0 {
		goto aN
	}
	aG = base.I32_trunc_sat_f64_u(bb)
	aZ = B
c2:
	if 2147483646 < uint32(aG) {
		goto aO
	}
	if base.F64_ne(bb, base.F64_convert_i32_u(aG)) != 0 {
		goto aO
	}
	kz = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(kz) <= uint32(aG) {
		goto S
	}
	kA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(kA) <= uint32(aG) {
		goto S
	}
	kB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP = *(*int64)(unsafe.Add(a, uint32(c+kB+aG<<3)))
	if aP == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(aP) {
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aP
T:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fN
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = qx
	if base.I32_wrap_i64(fN) != 0 {
		goto c4
	}
	fO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fO
	*(*float64)(unsafe.Add(a, uint32(b)+3352)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fO
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qy
	Fn1040(m, b+3368, b+992, aG)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = qA
c4:
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = qC
	a8 = 1
	u = aZ
U:
	hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	if fQ != 1 {
		goto c5
	}
	if fP != 1 {
		goto l
	}
	if base.F64_eq(hc, hd) != 0 {
		goto V
	}
l:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if fR != 1 {
		goto aP
	}
	tJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	if base.F64_ne(tJ, float64(1)) != 0 {
		goto aP
	}
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cN
	fS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fS
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qI
	a9 = b + 912
	a0 = b + 896
	kH = m.G0
	at = kH - 32
	m.G0 = at
	fT = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if fT != cN {
		goto c6
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	tK = *(*float64)(unsafe.Add(a, uint32(a9)))
	tL = *(*float64)(unsafe.Add(a, uint32(a0)))
	by = base.B2i32(qJ == 1) & base.F64_eq(tK, tL)
W:
	m.G0 = at + 32
	if by != 0 {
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
aP:
	ci = a8
	C = h
	aa = i
	cj = base.B2i32(base.I32_wrap_i64(fR) == 1)
aQ:
	if cj&1 != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qP
	Fn489(m, b+3272, b+880)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = qR
c7:
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = 1
	tO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	al = base.F64_add(tO, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = al
	if ci&1 != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qV
	Fn489(m, b+3256, b+864)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = qX
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	tP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	aU = base.F64_add(tP, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = aU
	if base.F64_lt(aU, float64(0)) != 0 {
		z = C
		A = aa
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if ei != 72 {
		goto c9
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aR
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aR
	}
	a1 = aa
	aH = base.I32_trunc_sat_f64_u(al)
da:
	if 2147483646 < uint32(aH) {
		goto aS
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aH)) != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	tQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ej = base.I32_trunc_sat_f64_u(tQ)
	ek = *(*int32)(unsafe.Add(a, _consts[71]))
	cl = ek + ej
	kL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(kL) <= uint32(aH) {
		goto db
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if uint32(aH) < uint32(kM) {
		goto dc
	}
db:
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = fU
m:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if kO != 0 {
		goto dd
	}
	fW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3224)) = base.F64_convert_i32_u(ej)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fW
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qY
	Fn1040(m, b+3240, b+752, aH)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = q0
dd:
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = q2
	y = a1
X:
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rk
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if el != 72 {
		goto de
	}
	if base.F64_gt(aU, float64(-1)) == 0 {
		goto aT
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) == 0 {
		goto aT
	}
	a2 = C
	aI = base.I32_trunc_sat_f64_u(aU)
df:
	if 2147483646 < uint32(aI) {
		goto aU
	}
	if base.F64_ne(aU, base.F64_convert_i32_u(aI)) != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	tR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	em = base.I32_trunc_sat_f64_u(tR)
	en = *(*int32)(unsafe.Add(a, _consts[71]))
	cn = en + em
	kT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(kT) <= uint32(aI) {
		goto dg
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if uint32(aI) < uint32(kU) {
		goto dh
	}
dg:
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = fX
n:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if kW != 0 {
		goto di
	}
	fZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = base.F64_convert_i32_u(em)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fZ
	rl = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rl
	Fn1040(m, b+3176, b+640, aI)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = rn
di:
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = rp
	D = a2
Y:
	he = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	hf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if f1 != 1 {
		goto dj
	}
	if f0 != 1 {
		z = D
		A = y
		goto h
	}
	if base.F64_eq(he, hf) != 0 {
		goto Z
	}
	z = D
	A = y
h:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if eq != 72 {
		goto dk
	}
	if base.F64_gt(al, float64(-1)) == 0 {
		goto aV
	}
	if base.F64_lt(al, float64(4.294967296e+09)) == 0 {
		goto aV
	}
	a3 = g
	aJ = base.I32_trunc_sat_f64_u(al)
dl:
	if 2147483646 < uint32(aJ) {
		goto aW
	}
	if base.F64_ne(al, base.F64_convert_i32_u(aJ)) != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ao = b + 3112
	tS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	er = base.I32_trunc_sat_f64_u(tS)
	es = *(*int32)(unsafe.Add(a, _consts[71]))
	cp = es + er
	k2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if uint32(k2) <= uint32(aJ) {
		goto dm
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if uint32(aJ) < uint32(k3) {
		goto dn
	}
dm:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = f2
	*(*int64)(unsafe.Add(a, uint32(ao))) = f2
o:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f4
	rK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rK
	if base.I32_wrap_i64(f4) != 0 {
		goto do
	}
	f5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = base.F64_convert_i32_u(er)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f5
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rL
	Fn1040(m, b+3096, b+432, aJ)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rN
do:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = rP
	T = a3
aa:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bG
	f6 = 4681445083407450112
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bG
	f7 = 4681446182919077888
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	Fn1171(m, b+3016, b+416, b+400, b+384)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f8
	sa = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sa
	cq = base.I32_wrap_i64(f8)
	if cq < 6 {
		goto ab
	}
	tT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if base.B2i32(cq == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tT) == 0) != 0 {
		goto ab
	}
	if cq|128 == 195 {
		goto ab
	}
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = f9
	ga = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f9
	Fn795(m, b+2968, b+368, b+352)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = se
dp:
	gb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gb
	gc = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gc
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = si
	Fn740(m, b+4408, b+336, b+320)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sk
	Fn1867(m, b+2920, b+304, 94184, 1208064)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bH
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bH
	if 1 < uint64(bH+-1) {
		goto dq
	}
	hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	hh = float64(0)
	if base.F64_gt(hg, hh)|base.F64_lt(hg, hh) == 1 {
		goto aX
	}
ac:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cP
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sr
	if 1 < uint64(cP+-1) {
		goto dr
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	hl = float64(0)
	if base.F64_gt(hk, hl)|base.F64_lt(hk, hl) == 1 {
		goto aY
	}
ad:
	lm = 0
	ln = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = ln + -1
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = sB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = 2
	ab = z
	ac = T
	ad = A
	ae = u
	af = t
	ag = q
	ah = r
	ai = n
	aj = j
	goto u
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pO
	kq = Fn1862(m, b+1232, b+1216)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if 0 < kq {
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
	goto aK
O:
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = fJ
	goto P
cX:
	if ea&-129 != 67 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pY
	Fn584(m, b+3416, b+1168, b+1152)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = p0
	t = S
	goto Q
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(a4, float64(0)) != 0 {
		goto dt
	}
	cf = 0
du:
	aF = cf
	aY = cf
	goto cY
dt:
	cf = -1
	goto du
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pS
	Fn1160(m, b+3432, b+1136, b+1120)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = pU
	t = aY
	goto Q
cZ:
	if aO&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = aY
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
		ec = b + 3480
		*(*int64)(unsafe.Add(a, uint32(ec)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ec))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3480)) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto P
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p4
	Fn1160(m, b+3400, b+1200, b+1184)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = p6
	t = S
	goto Q
S:
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fM
	goto T
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qu
	Fn1160(m, b+3304, b+1056, b+1040)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = qw
	a8 = base.B2i32(base.I32_wrap_i64(cM) == 1)
	u = B
	goto U
c1:
	if b8 != 67 {
		goto R
	}
	if cM != 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qo
	Fn584(m, b+3320, b+1088, b+1072)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = qq
	a8 = 1
	u = B
	goto U
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(bb, float64(0)) != 0 {
		goto dv
	}
	ch = 0
dw:
	aG = ch
	aZ = ch
	goto c2
dv:
	ch = -1
	goto dw
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qi
	Fn1160(m, b+3336, b+1024, b+1008)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = qk
	a8 = 1
	u = aZ
	goto U
c3:
	if aP&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = aZ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
		ed = b + 3384
		*(*int64)(unsafe.Add(a, uint32(ed)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ed))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = int64(uint64(aP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3384)) = base.F64_convert_i32_u(base.I32_wrap_i64(aP))
	goto T
V:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if ls == 1 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sN
	Fn489(m, b+2824, b+944)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = sP
dx:
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = 1
	tW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	ho = base.F64_add(tW, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = ho
	if a8 != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = sT
	Fn489(m, b+2808, b+928)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = sV
dy:
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = sX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 1
	tX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(tX, float64(-1))
	B = u
	S = t
	a4 = ho
	goto bY
c5:
	ee = base.I32_wrap_i64(fP)
	ef = base.I32_wrap_i64(fQ)
	if ef&-129 != 67 {
		goto dz
	}
	if ee&-129 == 67 {
		goto dA
	}
dz:
	if ef != ee {
		goto l
	}
	if base.I32_trunc_sat_f64_u(hc) != base.I32_trunc_sat_f64_u(hd) {
		goto l
	}
	goto V
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qG
	kG = Fn1850(m, b+976, b+960)
	a = m.M
	if kG != 0 {
		goto V
	}
	goto l
c6:
	eg = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	eh = base.I32_wrap_i64(fT)
	if eh&-129 != 67 {
		goto dB
	}
	if eg&-129 == 67 {
		qK = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = qK
		qL = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = qL
		qM = *(*int64)(unsafe.Add(a, uint32(a0)))
		*(*int64)(unsafe.Add(a, uint32(at))) = qM
		qN = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = qN
		kI = Fn1850(m, at+16, at)
		a = m.M
		by = kI
		goto W
	}
dB:
	if eh != eg {
		by = 0
		goto W
	}
	tM = *(*float64)(unsafe.Add(a, uint32(a9)))
	tN = *(*float64)(unsafe.Add(a, uint32(a0)))
	by = base.B2i32(base.I32_trunc_sat_f64_u(tM) == base.I32_trunc_sat_f64_u(tN))
	goto W
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 4607182418800017408
	gk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = gk
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if sC != gk {
		goto dC
	}
	tU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	if base.F64_ge(tU, float64(1)) != 0 {
		goto aZ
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
c9:
	if ei&-129 != 67 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ra
	Fn584(m, b+3208, b+816, b+800)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = rc
	y = aa
	goto X
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto dE
	}
	ck = 0
dF:
	a1 = ck
	aH = ck
	goto da
dE:
	ck = -1
	goto dF
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q6
	Fn1160(m, b+4472, b+784, b+768)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	y = a1
	goto X
dc:
	kN = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(ek+kN+aH<<3)))
	if aQ == 0 {
		fV = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fV
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = fV
		goto m
	}
	if !(18444492273895866367 < uint64(aQ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aQ
		goto m
	}
	if aQ&4398046511104 != 0 {
		Fn1739(m, b+4456, aQ)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = int64(uint64(aQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aQ))
	goto m
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = rg
	Fn1160(m, b+3192, b+848, b+832)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ri
	y = aa
	goto X
de:
	if el&-129 != 67 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rx
	Fn584(m, b+3144, b+704, b+688)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = rz
	D = C
	goto Y
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(aU, float64(0)) != 0 {
		goto dH
	}
	cm = 0
dI:
	a2 = cm
	aI = cm
	goto df
dH:
	cm = -1
	goto dI
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rt
	Fn1160(m, b+4440, b+672, b+656)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	D = a2
	goto Y
dh:
	kV = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aR = *(*int64)(unsafe.Add(a, uint32(en+kV+aI<<3)))
	if aR == 0 {
		fY = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = fY
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = fY
		goto n
	}
	if !(18444492273895866367 < uint64(aR)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aR
		goto n
	}
	if aR&4398046511104 != 0 {
		Fn1739(m, b+4424, aR)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = int64(uint64(aR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aR))
	goto n
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rD
	Fn1160(m, b+3128, b+736, b+720)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = rF
	D = C
	goto Y
dj:
	eo = base.I32_wrap_i64(f0)
	ep = base.I32_wrap_i64(f1)
	if ep&-129 != 67 {
		goto dJ
	}
	if eo&-129 == 67 {
		goto dK
	}
dJ:
	if ep != eo {
		z = D
		A = y
		goto h
	}
	if base.I32_trunc_sat_f64_u(he) != base.I32_trunc_sat_f64_u(hf) {
		z = D
		A = y
		goto h
	}
	goto Z
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rJ
	k1 = Fn1850(m, b+624, b+608)
	a = m.M
	if k1 != 0 {
		goto Z
	}
	z = D
	A = y
	goto h
dk:
	if eq&-129 != 67 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rZ
	Fn584(m, b+3048, b+496, b+480)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = r1
	T = g
	goto aa
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	if base.F64_gt(al, float64(0)) != 0 {
		goto dM
	}
	co = 0
dN:
	a3 = co
	aJ = co
	goto dl
dM:
	co = -1
	goto dN
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rT
	Fn1160(m, b+3064, b+464, b+448)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = rV
	T = a3
	goto aa
dn:
	k4 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(es+k4+aJ<<3)))
	if aS == 0 {
		f3 = 0
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = f3
		*(*int64)(unsafe.Add(a, uint32(ao))) = f3
		goto o
	}
	if !(18444492273895866367 < uint64(aS)) {
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(ao))) = aS
		goto o
	}
	if aS&4398046511104 != 0 {
		Fn1739(m, ao, aS)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = int64(uint64(aS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(base.I32_wrap_i64(aS))
	goto o
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r5
	Fn1160(m, b+3032, b+528, b+512)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = r7
	T = g
	goto aa
ab:
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = sg
	goto dp
aX:
	ge = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ge
	gf = 4681446732674891776
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = so
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ge
	Fn1187(m, b+2904, b+272, b+256)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = sq
	goto ac
dq:
	if bH == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sm
	cr = b + 288
	cO = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	if cO != 1 {
		goto dO
	}
	hi = *(*float64)(unsafe.Add(a, uint32(cr)))
	hj = float64(0)
	bz = base.F64_gt(hi, hj) | base.F64_lt(hi, hj)
ae:
	if bz == 0 {
		goto ac
	}
	goto aX
dO:
	c7 = *(*float64)(unsafe.Add(a, uint32(cr)))
	if cO&-129 == 67 {
		ld = 0
		le = *(*int32)(unsafe.Add(a, _consts[71]))
		lf = *(*int32)(unsafe.Add(a, uint32(le+base.I32_trunc_sat_f64_u(c7))))
		bz = base.B2i32(lf != ld)
		goto ae
	}
	if cO == 4 {
		bz = base.F64_ne(c7, float64(0))
		goto ae
	}
	bz = base.B2i32(base.I32_trunc_sat_f64_u(c7) != 0)
	goto ae
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	su = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sv
	Fn1867(m, b+2872, b+224, 94184, 1208136)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = gh
	gi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gi
	gj = 4681446732674891776
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gg
	Fn1171(m, b+2856, b+208, b+192, b+176)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = sz
	goto ad
dr:
	if cP == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = st
	cs = b + 240
	cQ = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	if cQ != 1 {
		goto dP
	}
	hm = *(*float64)(unsafe.Add(a, uint32(cs)))
	hn = float64(0)
	bA = base.F64_gt(hm, hn) | base.F64_lt(hm, hn)
af:
	if bA == 0 {
		goto ad
	}
	goto aY
dP:
	c8 = *(*float64)(unsafe.Add(a, uint32(cs)))
	if cQ&-129 == 67 {
		lh = 0
		li = *(*int32)(unsafe.Add(a, _consts[71]))
		lj = *(*int32)(unsafe.Add(a, uint32(li+base.I32_trunc_sat_f64_u(c8))))
		bA = base.B2i32(lj != lh)
		goto af
	}
	if cQ == 4 {
		bA = base.F64_ne(c8, float64(0))
		goto af
	}
	bA = base.B2i32(base.I32_trunc_sat_f64_u(c8) != 0)
	goto af
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = 0
	gl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = gl
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if sH != gl {
		goto dQ
	}
	et = 1
	tV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if base.F64_ge(tV, float64(0)) != 0 {
		ci = et
		C = D
		aa = y
		cj = et
		goto aQ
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
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sG
	lo = Fn1862(m, b+592, b+576)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if 0 < lo {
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
	goto aZ
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sL
	lq = Fn1862(m, b+560, b+544)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	ct = 1
	if lq < ct {
		ci = ct
		C = D
		aa = y
		cj = ct
		goto aQ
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
bF:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	if lE == 2 {
		s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s3
		s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
		*(*int64)(unsafe.Add(a, uint32(l0))) = s4
		goto an
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(gq+-1) {
		goto dR
	}
	hq = *(*float64)(unsafe.Add(a, uint32(l2)))
	hr = float64(0)
	if base.F64_gt(hq, hr)|base.F64_lt(hq, hr) == 1 {
		goto a0
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(d))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = 0
dS:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = cT
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = tf
	if 1 < uint64(cT+-1) {
		goto dT
	}
	hy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	hz = float64(0)
	if base.F64_gt(hy, hz)|base.F64_lt(hy, hz) == 1 {
		goto a2
	}
	goto r
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s8
	Fn1867(m, b+2744, b+80, 94184, 1208208)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = bI
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bI
	if 1 < uint64(bI+-1) {
		goto dU
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	hv = float64(0)
	if base.F64_gt(hu, hv)|base.F64_lt(hu, hv) != 1 {
		goto ag
	}
a3:
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = te
	goto dS
dR:
	if gq == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	s5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s6
	cu = b + 96
	cR = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	if cR != 1 {
		goto dV
	}
	hs = *(*float64)(unsafe.Add(a, uint32(cu)))
	ht = float64(0)
	bB = base.F64_gt(hs, ht) | base.F64_lt(hs, ht)
ah:
	if bB == 0 {
		goto a1
	}
	goto a0
dV:
	c9 = *(*float64)(unsafe.Add(a, uint32(cu)))
	if cR&-129 == 67 {
		lF = 0
		lG = *(*int32)(unsafe.Add(a, _consts[71]))
		lH = *(*int32)(unsafe.Add(a, uint32(lG+base.I32_trunc_sat_f64_u(c9))))
		bB = base.B2i32(lH != lF)
		goto ah
	}
	if cR == 4 {
		bB = base.F64_ne(c9, float64(0))
		goto ah
	}
	bB = base.B2i32(base.I32_trunc_sat_f64_u(c9) != 0)
	goto ah
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	tb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tc
	Fn1867(m, b+2728, b+48, 320, 1208280)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = gs
	goto a3
dU:
	if bI == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ta
	cv = b + 64
	cS = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	if cS != 1 {
		goto dW
	}
	hw = *(*float64)(unsafe.Add(a, uint32(cv)))
	hx = float64(0)
	bC = base.F64_gt(hw, hx) | base.F64_lt(hw, hx)
ai:
	if bC != 0 {
		goto a3
	}
	goto ag
dW:
	da = *(*float64)(unsafe.Add(a, uint32(cv)))
	if cS&-129 == 67 {
		lJ = 0
		lK = *(*int32)(unsafe.Add(a, _consts[71]))
		lL = *(*int32)(unsafe.Add(a, uint32(lK+base.I32_trunc_sat_f64_u(da))))
		bC = base.B2i32(lL != lJ)
		goto ai
	}
	if cS == 4 {
		bC = base.F64_ne(da, float64(0))
		goto ai
	}
	bC = base.B2i32(base.I32_trunc_sat_f64_u(da) != 0)
	goto ai
a2:
	lQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = tj
	Fn128(m, b+2712, lQ, b+16)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto bc
dT:
	if cT == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = f
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = th
	cw = b + 32
	cU = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	if cU != 1 {
		goto dX
	}
	hA = *(*float64)(unsafe.Add(a, uint32(cw)))
	hB = float64(0)
	bD = base.F64_gt(hA, hB) | base.F64_lt(hA, hB)
aj:
	if bD == 0 {
		goto r
	}
	goto a2
dX:
	db = *(*float64)(unsafe.Add(a, uint32(cw)))
	if cU&-129 == 67 {
		lN = 0
		lO = *(*int32)(unsafe.Add(a, _consts[71]))
		lP = *(*int32)(unsafe.Add(a, uint32(lO+base.I32_trunc_sat_f64_u(db))))
		bD = base.B2i32(lP != lN)
		goto aj
	}
	if cU == 4 {
		bD = base.F64_ne(db, float64(0))
		goto aj
	}
	bD = base.B2i32(base.I32_trunc_sat_f64_u(db) != 0)
	goto aj
bd:
	ew = int32(tk)
	m.G0 = b
	ex = *(*int32)(unsafe.Add(a, uint32(ew+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = b + 2708
	ez = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if ez == 0 {
		goto a4
	}
	if ey == 0 {
		goto a4
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if lT == ey {
		goto dY
	}
	cy = 0
dZ:
	if cy != 0 {
		lU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
		lV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
		lW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
		lX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
		lY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
		lZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
		l4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
		l5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
		l6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
		l7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
		l8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
		l9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
		ma = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
		dc = cy
		h = l9
		g = ma
		i = l8
		k = l7
		l = l6
		o = l5
		p = l4
		s = lZ
		v = lY
		aw = lX
		bc = lW
		bd = lV
		be = lU
		dd = ex
		goto a5
	}
	Fn22(m, cx, ex)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	cy = ez
	goto dZ
}
func Fn168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, ac, ad, ae, q, r, af, ag, ah int32
	var ai, aj, s, ak, al, am, t, u, v, l, i, an, ao, ap, h, j int32
	var w, aq, x, ar, n, y, z, as, at, A, au, av, aw, ax, ay, az int32
	var aA, B, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, o, C, aN, aO, aP, aQ int64
	var aR, aS, p, aT, D, aU, aV, aW, aX, e, aY, aZ, a0, a1, a2, a3 int64
	var E, F, G, H, I, J, K, k, L, f, N, O, P, a4, Q, R int64
	var c, a5, a6, g, a7, a8, a9, ba, bb, bc, bd, be, S int64
	var bf, T, U, d float64
	V = m.G0
	b = V - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(W-(b+736)) < 131073 {
		goto d
	}
	Fn390(m, b+736)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	Fn1867(m, b+720, b+448, 67256, 1157520)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Z = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn1867(m, b+704, b+432, 94016, 1157592)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	Fn529(m, b+688, b+416, 69208, b+400, 1157664, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn1867(m, b+688, b+384, 94000, 1157736)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l5))) = C
	if base.I32_wrap_i64(o) != 7 {
		goto i
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto j
	}
i:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	Fn1867(m, b+688, b+368, 94032, 1157808)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	Fn1867(m, b+688, b+352, 94032, 1157880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	T = *(*float64)(unsafe.Add(a, uint32(b)+720))
	U = *(*float64)(unsafe.Add(a, uint32(b)+704))
	D = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if D != 1 {
		goto k
	}
	if p != 1 {
		goto b
	}
	if base.F64_ne(T, U) != 0 {
		goto b
	}
e:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[79]))
	ai = Fn1738(m, ag, 6)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	s = ai + aj
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 176
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	Fn165(m, b+528, b+304, l2, b+288, b+272, b+256, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
n:
	m.G0 = b + 2784
	return
a:
	return
b:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[79]))
	az = Fn1738(m, ax, 6)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[71]))
	B = az + aA
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 179
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	Fn168(m, b+528, b+224, l2, b+208, b+192, b+176, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto l
j:
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	t = 72
	u = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[127]))))
	l = u * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	if uint32(an) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))) = i + v
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(i)>>4)))) = uint8(t)
	h = i
p:
	j = am + h
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	E = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	w = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(w)))
	G = *(*int64)(unsafe.Add(a, uint32(w)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	I = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(I) {
		goto r
	}
	J = I
s:
	k = J
f:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[71]))
	A = at + h
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	if k == 0 {
		goto t
	}
	L = k
u:
	*(*int64)(unsafe.Add(a, uint32(A+as)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	N = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	Fn214(m, b+688, b+128, b+112, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn471(m, b+592, b+64, b+48, b+32, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn1756(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 67216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = base.I32_wrap_i64(p)
	r = base.I32_wrap_i64(D)
	if r&-129 != 67 {
		goto v
	}
	if q&-129 == 67 {
		goto w
	}
v:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(U) {
		goto e
	}
	goto b
w:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	af = Fn1850(m, b+336, b+320)
	a = m.M
	if af == 0 {
		goto b
	}
	goto e
o:
	ap = Fn1760(m, v, t)
	a = m.M
	h = ap
	goto p
c:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
y:
	k = base.I64_extend_i32_u(z) | -2212217395085312
	goto f
r:
	J = 9221120237041090560
	goto s
g:
	aq = 0
	x = Fn1738(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[71]))
	n = x + ar
	K = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(K) < 4294967296 {
		goto z
	}
	y = 2
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	z = x
	goto y
z:
	y = 1
	goto A
t:
	L = -2243003720663040
	goto u
m:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto n
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dY, b, dZ, d0, d1, d2, d3, L, D, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, am, aL, eg, eh, ei, aM, aN, aO, an, N, ej int32
	var ek, el, O, P, em, en, eo, ep, eq, er, aP, aQ, aR, ao, Q, es int32
	var et, eu, E, R, aS, ev, aT, ew, ap, aU, aV, ex, ey, aW, ez, eA int32
	var eB, eC, eD, eE, eF, eG, aX, eH, eI, eJ, aY, aZ, a0, aq, S, eK int32
	var eL, eM, F, T, a1, eN, a2, eO, ar, a3, a4, eP, eQ, a5, eR, eS int32
	var a6, eT, eU, eV, a7, a8, a9, as, U, eW, eX, eY, V, W, ba, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, C, e, X, e9, bb, fa, fb int32
	var fc, fd, p, fe, ff, fg, fh, fi, at, fj, fk, fl, bc, s, bd, au int32
	var fm, fn, fo, be, fp, fq, fr, bf, t, bg, av, fs, ft, fu, bh, fv int32
	var fw, fx, fy, fz, fA, fB, fC, bi, bj, fD, fE, fF, fG, fH, fI, fJ int32
	var bk, bl, aw, Y, fK, fL, fM, G, Z, bm, fN, bn, fO, ax, bo, bp int32
	var fP, fQ, bq, fR, fS, fT, fU, fV, br, bs, ay, aa, fW, fX, fY, H int32
	var ab, bt, fZ, bu, f0, az, bv, bw, f1, f2, bx, f3, f4, f5, by, u int32
	var bz, aA, f6, f7, f8, bA, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var bB, bC, v, bD, aB, gj, gk, gl, bE, gm, gn, gp, bF, bG, w, bH int32
	var aC, gq, gr, gs, bI, gt, gu, gv, gw, gx, gy, gz, bJ, bK, aD, ac int32
	var gA, gB, gC, I, ad, bL, gD, bM, gE, aE, bN, bO, gF, gG, bP, gH int32
	var gI, gJ, gK, bQ, gL, bR, gM, gN, gO, gP, gQ, bS, bT, bU, aF, ae int32
	var gR, gS, gT, J, af, bV, gU, bW, gV, aG, bX, bY, gW, gX, bZ, gY int32
	var gZ, g0 int32
	var c, b0, b1, g1, g2, g3, g4, b2, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, b3, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, b4, b5 int64
	var hq, hr, hs, ht, b6, b7, hu, hv, hw, hx, b8, b9, ca, hy, hz, hA int64
	var hB, cb, cc, cd, ce, hC, hD, cf, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, cg, ch, ci, cj, ck, ag, cl, cm, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, cn, co, cp, cq, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var in, io, ip, iq, cr, cs, ir, is, it, iu, iv, iw, aH, aI, ix, iy int64
	var iz, iA, iB, iC, iD, iE, ct, cu, cv, cw, cx, ah, cy, cz, iF, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, cA, cB, cC, cD, iQ, iR, iS int64
	var iT, cE, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cF, cG, i3, i4, i5 int64
	var i6, i7, i8, i9, ja, cH, cI, cJ, cK, jb, jc, jd, je, jf, jg, cL int64
	var cM, jh, ji, jj, jk, cN, cO, jl, jm, aJ, cP, jn, jo, jp, jq, jr int64
	var js, jt, ju, jv, jw, cQ, jx, jy, jz, jA, jB, jC, jD, cR, cS, x int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT int64
	var jU, jV, y, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, cT, kk, kl, km, cU int64
	var cV, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int64
	var kC, kD, kE, cW, cX, cY, kF, kG, kH, cZ, c0, kI, kJ, kK, kL, kM int64
	var kN, c1, kO, kP, kQ, kR, kS, kT, kU, c2, c3, c4, c5, c6, ai, c7 int64
	var c8, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, c9, k8 int64
	var k9, la, da, db, lb, lc, ld, le, lf, lg, lh, li, lj, lk, dc, dd int64
	var ll, de, lm, ln, lo, lp, lq, df, dg, dh, di, dj, aj, dk, dl, lr int64
	var ls, lt, lu, lv, dm, dn, lw, do, lx, ly, lz, lA, lB, lC, lD, lE int64
	var lF, lG, lH, lI, lJ, z, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, dp, dq, l6, dr, l7, l8, l9, ma, mb, mc int64
	var md, ds, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, A, mq int64
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, B int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int64
	var mW, mX, mY, mZ, m0, m1, dt, m2, m3, m4, m5, m6, m7, m8, m9, na int64
	var nb, nc, du, dv, nd, dw, ne, nf, ng, nh, ni, dx, dy, dz, dA, dB int64
	var ak, dC, dD, nj, nk, nl, nm, nn, dE, dF, no, dG, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, q, nC, nD, nE, nF, nG, nH int64
	var nI, nJ, nK, nL, dH, dI, dJ, dK, dL, dM, dN, al, dO, r, dP, dQ int64
	var dR, nM, dS, dT, g, nN, nO int64
	var K, dU, nP, h, nQ, i, nR, dV, aK, j, nS, nT, nU, d, nV, nW float64
	var nX, nY, nZ, n0, n1, n2, dW, dX, n3, k, l, n4, f, n5, n6, n7 float64
	var n8, n9, n, o float64
	_, _, _, _ = d4, e9, fe, ff
	dY = m.G0
	b = dY - 5616
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(dZ-(b+3568)) < 131073 {
		goto y
	}
	Fn390(m, b+3568)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
y:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	d1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d1 == 0 {
		goto aj
	}
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b0
	b1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b1
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b1
	Fn529(m, b+3264, b+2736, 82856, b+2720, 1093728, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = g4
	Fn1867(m, b+3264, b+2704, 68192, 1093800)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if b2 != 1 {
		goto ak
	}
	if base.F64_eq(K, float64(0)) != 0 {
		goto z
	}
	if base.F64_eq(K, float64(5)) != 0 {
		goto f
	}
	if base.F64_eq(K, float64(1)) != 0 {
		goto A
	}
	if base.F64_eq(K, float64(3)) != 0 {
		goto B
	}
C:
	gQ = *(*int32)(unsafe.Add(a, _consts[71]))
	bS = 72
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[127]))))
	aF = bT * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128])))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[129])))
	if uint32(gR) <= uint32(ae) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128]))) = ae + bU
	gS = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(ae)>>4)))) = uint8(bS)
	J = ae
am:
	af = gQ + J
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	dH = 4645568568748933120
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dH
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dH
	bV = b + 2688
	o = *(*float64)(unsafe.Add(a, uint32(bV)))
	dJ = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	dK = dJ + -1
	if 3 < uint64(dK) {
		goto g
	}
	switch base.I32_wrap_i64(dK) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto an
	}
	dL = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(dL) {
		goto ao
	}
	dM = dL
ap:
	al = dM
D:
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[71]))
	bZ = gX + J
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 1
	if al == 0 {
		goto aq
	}
	dO = al
ar:
	*(*int64)(unsafe.Add(a, uint32(bZ+gW)+16)) = dO
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = r
	dP = 4645568568748933120
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dP
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(J)
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dR
	nM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = nM
	Fn214(m, b+3264, b+2672, b+2656, b+2640, b+2624)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dT
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g
	Fn471(m, b+2800, b+2608, b+2592, b+2576, b+2560)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nO
	Fn1756(m, b+2544)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	m.G0 = b + 5616
	return
aj:
	Fn1758(m, 42, 67216)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1758(m, 42, 67216)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1758(m, 42, 67216)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cL
	cM = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cM
	jh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cL
	Fn529(m, b+3552, b+2528, 68192, b+2512, 1094808, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = 4607182418800017408
	jj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jk
	Fn1867(m, b+3264, b+2496, 83024, 1094880)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cN
	jl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jm
	Fn1867(m, b+3264, b+2480, 69144, 1094952)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aJ
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cP
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l4))) = cP
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[79]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	dV = float64(0)
	X = base.I32_wrap_i64(aJ)
	e9 = base.B2i32(X != 72)
	aK = dV
	bb = e7
	j = dV
au:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = j
	if X != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
	nS = *(*float64)(unsafe.Add(a, uint32(l4)))
	fa = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(nS))))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(fa)
aw:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if jp != 1 {
		goto E
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if jq != 1 {
		goto E
	}
	nT = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	nU = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if base.F64_lt(nT, nU) == 0 {
		goto F
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = j
	if X != 72 {
		goto ay
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto G
	}
	u = base.I32_trunc_sat_f64_u(j)
az:
	if 2147483646 < uint32(u) {
		goto H
	}
	if base.F64_ne(j, base.F64_convert_i32_u(u)) != 0 {
		goto H
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bz = base.I32_trunc_sat_f64_u(n4)
	aA = e + bz
	f6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(f6) <= uint32(u) {
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(f7) <= uint32(u) {
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	z = *(*int64)(unsafe.Add(a, uint32(e+f8+u<<3)))
	if z == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(z) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = z
j:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dq
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = l6
	if base.I32_wrap_i64(dq) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(bz)
	dr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dr
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = l7
	Fn1040(m, b+3488, b+1536, u)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
aB:
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = l9
k:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mb
	f = aK
I:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = f
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	Fn1867(m, b+3264, b+1520, 30944, 1095024)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ds
	me = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if mf != 1 {
		goto J
	}
	if ds != 1 {
		goto J
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if base.F64_lt(n5, n6) != 0 {
		goto K
	}
aC:
	if bb&1 != 0 {
		goto aD
	}
	gK = 0
	bQ = Fn1738(m, gK, 6)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, _consts[71]))
	bR = bQ + gL
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bR))) = e8 + 295
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(bQ)
aD:
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nB
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = q
	nC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nJ
	Fn31(m, b+3264, b+1472, l1, b+1456, b+1440, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nL
	aK = f
	bb = 1
	j = base.F64_add(j, float64(1))
	goto au
f:
	hm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hn
	Fn1867(m, b+3552, b+832, 82880, 1094088)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hp
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = b4
	b5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = b5
	hq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b5
	Fn529(m, b+3264, b+816, 82912, b+800, 1094160, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ht
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = b6
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b7
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	Fn529(m, b+3520, b+784, 82936, b+768, 1094232, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hx
	Fn1867(m, b+3264, b+752, 80136, 1094304)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = b9
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(l2))) = b9
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ca != 72 {
		goto aE
	}
	ef = 0
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	nP = *(*float64)(unsafe.Add(a, uint32(l3)))
	aL = am + base.I32_trunc_sat_f64_u(nP)
	eg = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if eg == ef {
		goto aF
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hB
	Fn1867(m, b+3440, b+592, 68168, 1094376)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cb = 4680436831244779520
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cb
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hC
	Fn1159(m, b+3472, b+576, b+560, b+544)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
aG:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hI
	en = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if en == 0 {
		goto aH
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hM
	Fn1867(m, b+3424, b+496, 68168, 1094448)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hQ
	Fn1867(m, b+3392, b+480, 82976, 1094520)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hT
	Fn1159(m, b+3456, b+464, b+448, b+432)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
aI:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = h7
aJ:
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cr
	cs = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cs
	ir = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	Fn1172(m, l2, b+352, b+336)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if ca != 72 {
		goto aK
	}
	eG = 0
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	nQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int32)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(nQ))+12))
	if eH == eG {
		goto aL
	}
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iw
	Fn1867(m, b+3264, b+192, 68168, 1094664)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iA
	Fn1159(m, b+3264, b+176, b+160, b+144)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iC
aM:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = iL
	eS = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[71]))
	nR = *(*float64)(unsafe.Add(a, uint32(l3)))
	eT = *(*int32)(unsafe.Add(a, uint32(a6+base.I32_trunc_sat_f64_u(nR))+12))
	if eT == eS {
		goto aN
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iP
	Fn1867(m, b+3264, b+80, 68168, 1094736)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cC
	cD = 4680440129779662848
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iQ
	Fn1159(m, b+3264, b+64, b+48, b+32)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = iT
aO:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = i0
aP:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jg
	goto h
z:
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g8
	Fn1867(m, b+3536, b+928, 82888, 1093872)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if d6 != 1 {
		goto aQ
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ha
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_add(dU, float64(1))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hd
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = b3
	if base.I32_wrap_i64(b3) == 0 {
		goto as
	}
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hh
	Fn529(m, b+3488, b+896, 82888, b+880, 1093944, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = dU
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if d9 == 0 {
		goto at
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hl
	Fn529(m, b+3504, b+864, 82880, b+848, 1094016, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto f
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto h
ak:
	L = base.I32_trunc_sat_f64_u(K)
	D = base.I32_wrap_i64(b2)
	if D != 1 {
		goto aS
	}
	if L == 0 {
		goto z
	}
aS:
	d4 = base.B2i32(D != 1)
	if D != 1 {
		goto aT
	}
	if L == 5 {
		goto f
	}
aT:
	if D != 1 {
		goto aU
	}
	if L == 1 {
		goto A
	}
aU:
	if D != 1 {
		goto C
	}
	if L != 3 {
		goto C
	}
	goto B
aQ:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hc
	Fn477(m, b+3264, b+912)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto aR
aE:
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ib
	Fn1867(m, b+3408, b+736, 68168, 1258968)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cp
	cq = 4680436831244779520
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cn
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ic
	Fn1159(m, b+3264, b+720, b+704, b+688)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ii
	Fn1867(m, b+3312, b+672, 68168, 1259040)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ik
	Fn1867(m, b+3296, b+656, 82976, 1259112)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = in
	Fn1159(m, b+3472, b+640, b+624, b+608)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto aJ
aF:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	aN = 72
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[127]))))
	an = aM * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[128])))
	ej = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[129])))
	if uint32(ej) <= uint32(N) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[128]))) = N + aO
	ek = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(N)>>4)))) = uint8(aN)
	O = N
aW:
	P = am + O
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = -536561674271736
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(O)
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hE
	Fn804(m, b+3472, b+528, b+512)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aG
aV:
	el = Fn1760(m, aO, aN)
	a = m.M
	O = el
	goto aW
aH:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hY
	Fn1867(m, b+3264, b+416, 82976, 1094592)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = h0
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	aQ = 72
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[127]))))
	ao = aP * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[128])))
	es = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[129])))
	if uint32(es) <= uint32(Q) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[128]))) = Q + aR
	et = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(et+int32(uint32(Q)>>4)))) = uint8(aQ)
	E = Q
aY:
	R = am + E
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h2
	aS = b + 400
	h = *(*float64)(unsafe.Add(a, uint32(aS)))
	cg = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	ch = cg + -1
	if 3 < uint64(ch) {
		goto l
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aZ
	}
	ci = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ci) {
		goto a0
	}
	cj = ci
a1:
	ag = cj
L:
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[71]))
	aW = ey + E
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	if ag == 0 {
		goto a2
	}
	cl = ag
a3:
	*(*int64)(unsafe.Add(a, uint32(aW+ex)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(E)
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h3
	Fn804(m, b+3456, b+384, b+368)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aI
aX:
	eu = Fn1760(m, aR, aQ)
	a = m.M
	E = eu
	goto aY
l:
	ag = cg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto L
aZ:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
a4:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aV = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a5:
	ag = base.I64_extend_i32_u(aV) | -2212217395085312
	goto L
a0:
	cj = 9221120237041090560
	goto a1
M:
	ev = 0
	aT = Fn1738(m, ev, 4)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, _consts[71]))
	ap = aT + ew
	ck = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(h, float64(0))
	if uint64(ck) < 4294967296 {
		goto a6
	}
	aU = 2
a7:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aU
	aV = aT
	goto a5
a6:
	aU = 1
	goto a7
a2:
	cl = -2243003720663040
	goto a3
aK:
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i2
	Fn1867(m, b+3264, b+320, 68168, 1259184)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i6
	Fn1159(m, b+3264, b+304, b+288, b+272)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ja
	Fn1867(m, b+3264, b+256, 68168, 1259256)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cJ
	cK = 4680440129779662848
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	jb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jb
	Fn1159(m, b+3264, b+240, b+224, b+208)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = je
	goto aP
aL:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	aZ = 72
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[127]))))
	aq = aY * 12
	S = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[128])))
	eK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[129])))
	if uint32(eK) <= uint32(S) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[128]))) = S + a0
	eL = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(eL+int32(uint32(S)>>4)))) = uint8(aZ)
	F = S
a9:
	T = aX + F
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iE
	a1 = b + 128
	i = *(*float64)(unsafe.Add(a, uint32(a1)))
	ct = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	cu = ct + -1
	if 3 < uint64(cu) {
		goto m
	}
	switch base.I32_wrap_i64(cu) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ba
	}
	cv = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cv) {
		goto bb
	}
	cw = cv
bc:
	ah = cw
N:
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[71]))
	a5 = eQ + F
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	if ah == 0 {
		goto bd
	}
	cy = ah
be:
	*(*int64)(unsafe.Add(a, uint32(a5+eP)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(F)
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iF
	Fn804(m, b+3264, b+112, b+96)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iJ
	goto aM
a8:
	eM = Fn1760(m, a0, aZ)
	a = m.M
	F = eM
	goto a9
m:
	ah = ct<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto N
ba:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
bf:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	a4 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bg:
	ah = base.I64_extend_i32_u(a4) | -2212217395085312
	goto N
bb:
	cw = 9221120237041090560
	goto bc
O:
	eN = 0
	a2 = Fn1738(m, eN, 4)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, _consts[71]))
	ar = a2 + eO
	cx = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(i, float64(0))
	if uint64(cx) < 4294967296 {
		goto bh
	}
	a3 = 2
bi:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a3
	a4 = a2
	goto bg
bh:
	a3 = 1
	goto bi
bd:
	cy = -2243003720663040
	goto be
aN:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[127]))))
	as = a7 * 12
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[128])))
	eW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[129])))
	if uint32(eW) <= uint32(U) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[128]))) = U + a9
	eX = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(U)>>4)))) = uint8(a8)
	V = U
bk:
	W = a6 + V
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = -536561674271688
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	ba = 16
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V + ba
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(V)
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iU
	Fn804(m, b+3264, b+ba, b)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = iY
	goto aO
bj:
	eY = Fn1760(m, a9, a8)
	a = m.M
	V = eY
	goto bk
av:
	jn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jo
	Fn1167(m, b+3536, b+2464)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto aw
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+3352))
	fe = base.B2i32(p != 72)
	ff = base.B2i32(p&-129 != 67)
	d = aK
P:
	if p != 72 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
	nV = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	fg = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(nV))))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(fg)
	at = b + 3536
Q:
	nW = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_lt(d, base.F64_add(nW, float64(-1))) == 0 {
		goto bm
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fj != 72 {
		goto bn
	}
	nX = *(*float64)(unsafe.Add(a, uint32(l3)))
	fk = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(nX))+12))
	if fk == 0 {
		goto bo
	}
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jD
	Fn1867(m, b+3264, b+2288, 68168, 1095168)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cR
	if p != 72 {
		goto bp
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto R
	}
	s = base.I32_trunc_sat_f64_u(d)
bq:
	if 2147483646 < uint32(s) {
		goto S
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto S
	}
	nY = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bd = base.I32_trunc_sat_f64_u(nY)
	au = e + bd
	fm = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(fm) <= uint32(s) {
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(fn) <= uint32(s) {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)+4))
	x = *(*int64)(unsafe.Add(a, uint32(e+fo+s<<3)))
	if x == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(x) {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = x
o:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dn
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = lw
	if base.I32_wrap_i64(dn) != 0 {
		goto bs
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(bd)
	do = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = do
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = lx
	Fn1040(m, b+3408, b+2176, s)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
bs:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lz
p:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lD = *(*int64)(unsafe.Add(a, uint32(l3)))
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lC
	Fn1159(m, b+3264, b+2160, b+2144, b+2128)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lH
bt:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lJ
	d = base.F64_add(d, float64(1))
	goto P
E:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ju
	fc = Fn1862(m, b+2448, b+2432)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == -1 {
		goto ax
	}
	goto F
bl:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jw
	Fn1167(m, b+3264, b+2416)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cQ
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jx
	if cQ == 1 {
		at = b + 3536
		goto Q
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jz
	Fn489(m, b+3264, b+2400)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	at = b + 3264
	goto Q
n:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dm
	goto o
b:
	br = 72
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[127]))))
	ay = C * 12
	aa = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[128])))
	fW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[129])))
	if uint32(fW) <= uint32(aa) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[128]))) = aa + bs
	fX = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(fX+int32(uint32(aa)>>4)))) = uint8(br)
	H = aa
bv:
	ab = e + H
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lq
	bt = b + 2000
	l = *(*float64)(unsafe.Add(a, uint32(bt)))
	df = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	dg = df + -1
	if 3 < uint64(dg) {
		goto q
	}
	switch base.I32_wrap_i64(dg) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bw
	}
	dh = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dh) {
		goto bx
	}
	di = dh
by:
	aj = di
T:
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[71]))
	bx = f2 + H
	*(*int32)(unsafe.Add(a, uint32(bx))) = 1
	if aj == 0 {
		goto bz
	}
	dk = aj
bA:
	*(*int64)(unsafe.Add(a, uint32(bx+f1)+16)) = dk
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(H)
	lr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ls = *(*int64)(unsafe.Add(a, uint32(l3)))
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lr
	Fn804(m, b+3264, b+1984, b+1968)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lv
	goto bt
c:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dd
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ll
	if base.I32_wrap_i64(dd) != 0 {
		goto bB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(bg)
	de = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = de
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lm
	Fn1040(m, b+3456, b+2016, t)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
bB:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = lo
	goto b
r:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dc
	goto c
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = d
	if p != 72 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	fB = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n0))))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(fB)
bD:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if kv != 1 {
		goto U
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if kw != 1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 2
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bi = base.F64_lt(n1, n2)
	if bi != 0 {
		goto bE
	}
	dW = float64(0)
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = dW
	if bi != 0 {
		goto V
	}
W:
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lk
	goto h
bn:
	ke = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kh
	Fn1867(m, b+3264, b+2384, 68168, 1259400)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = d
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kj
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cT
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = km
	Fn1160(m, b+3264, b+2368, b+2352)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = cV
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kp
	Fn1159(m, b+3520, b+2336, b+2320, b+2304)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto P
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = d
	if p != 72 {
		goto bG
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto X
	}
	t = base.I32_trunc_sat_f64_u(d)
bH:
	if 2147483646 < uint32(t) {
		goto Y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto Y
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bg = base.I32_trunc_sat_f64_u(nZ)
	av = e + bg
	fs = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(fs) <= uint32(t) {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(ft) <= uint32(t) {
		goto r
	}
	fu = *(*int32)(unsafe.Add(a, uint32(av)+4))
	y = *(*int64)(unsafe.Add(a, uint32(e+fu+t<<3)))
	if y == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(y) {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = y
	goto c
bp:
	if p&-129 != 67 {
		goto bJ
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jN
	Fn584(m, b+3264, b+2240, b+2224)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jP
	goto p
R:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bK
	}
	bc = 0
bL:
	s = bc
	goto bq
bK:
	bc = -1
	goto bL
S:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jH
	Fn1160(m, b+3264, b+2208, b+2192)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jJ
	goto p
br:
	if x&4398046511104 != 0 {
		be = b + 3264
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto o
bJ:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jT
	Fn1160(m, b+3264, b+2272, b+2256)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jV
	goto p
bG:
	if p&-129 != 67 {
		goto bM
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j5
	Fn584(m, b+3264, b+2080, b+2064)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = j7
	goto b
X:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bN
	}
	bf = 0
bO:
	t = bf
	goto bH
bN:
	bf = -1
	goto bO
Y:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jZ
	Fn1160(m, b+3264, b+2048, b+2032)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = j1
	goto b
bI:
	if y&4398046511104 != 0 {
		bh = b + 3264
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto c
bM:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kb
	Fn1160(m, b+3264, b+2112, b+2096)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = kd
	goto b
bC:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ks
	Fn1167(m, b+3264, b+1952)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ku
	goto bD
V:
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fE != 72 {
		goto bP
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fF = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n3))+12))
	if fF == 0 {
		goto bQ
	}
	kB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kE
	Fn1867(m, b+3264, b+1808, 68168, 1095240)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = d
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cX
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cY
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kH
	Fn1160(m, b+3264, b+1792, b+1776)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c0
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kK
	Fn1159(m, b+3264, b+1760, b+1744, b+1728)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = kN
bR:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = k1
bS:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = li
	goto W
U:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kA
	bj = Fn1862(m, b+1936, b+1920)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 2
	if bj == -1 {
		goto bT
	}
	dX = float64(0)
bU:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = dX
	if bj != -1 {
		goto W
	}
	goto V
bE:
	dW = float64(1)
	goto bF
bT:
	dX = float64(1)
	goto bU
bP:
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = k5
	Fn1867(m, b+3264, b+1904, 68168, 1259472)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = d
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = k7
	c9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c9
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = la
	Fn1160(m, b+3264, b+1888, b+1872)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = db
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ld
	Fn1159(m, b+3264, b+1856, b+1840, b+1824)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lg
	goto bS
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = d
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c1
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c1
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kQ
	Fn1160(m, b+3264, b+1712, b+1696)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = kS
	bk = 72
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[127]))))
	aw = C * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[128])))
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[129])))
	if uint32(fK) <= uint32(Y) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[128]))) = Y + bl
	fL = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(fL+int32(uint32(Y)>>4)))) = uint8(bk)
	G = Y
bW:
	Z = e + G
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kU
	bm = b + 1680
	k = *(*float64)(unsafe.Add(a, uint32(bm)))
	c2 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	c3 = c2 + -1
	if 3 < uint64(c3) {
		goto s
	}
	switch base.I32_wrap_i64(c3) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bX
	}
	c4 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(c4) {
		goto bY
	}
	c5 = c4
bZ:
	ai = c5
Z:
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[71]))
	bq = fQ + G
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	if ai == 0 {
		goto b0
	}
	c7 = ai
b1:
	*(*int64)(unsafe.Add(a, uint32(bq+fP)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(G)
	kV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kW = *(*int64)(unsafe.Add(a, uint32(l3)))
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kV
	Fn804(m, b+3264, b+1664, b+1648)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = kZ
	goto bR
bV:
	fM = Fn1760(m, bl, bk)
	a = m.M
	G = fM
	goto bW
s:
	ai = c2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto Z
bX:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto s
	}
b2:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
b3:
	ai = base.I64_extend_i32_u(bp) | -2212217395085312
	goto Z
bY:
	c5 = 9221120237041090560
	goto bZ
aa:
	fN = 0
	bn = Fn1738(m, fN, 4)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, _consts[71]))
	ax = bn + fO
	c6 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(k, float64(0))
	if uint64(c6) < 4294967296 {
		goto b4
	}
	bo = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bo
	bp = bn
	goto b3
b4:
	bo = 1
	goto b5
b0:
	c7 = -2243003720663040
	goto b1
bu:
	fY = Fn1760(m, bs, br)
	a = m.M
	H = fY
	goto bv
q:
	aj = df<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto T
bw:
	if base.F64_ge(l, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto q
	}
b6:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	bw = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
b7:
	aj = base.I64_extend_i32_u(bw) | -2212217395085312
	goto T
bx:
	di = 9221120237041090560
	goto by
ab:
	fZ = 0
	bu = Fn1738(m, fZ, 4)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[71]))
	az = bu + f0
	dj = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(l, float64(0))
	if uint64(dj) < 4294967296 {
		goto b8
	}
	bv = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bv
	bw = bu
	goto b7
b8:
	bv = 1
	goto b9
bz:
	dk = -2243003720663040
	goto bA
i:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dp
	goto j
ay:
	if X&-129 != 67 {
		goto ca
	}
	lO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lR
	Fn584(m, b+3264, b+1600, b+1584)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lT
	goto k
G:
	if base.F64_gt(j, float64(0)) != 0 {
		goto cb
	}
	by = 0
cc:
	u = by
	goto az
cb:
	by = -1
	goto cc
H:
	lK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lN
	Fn1160(m, b+3504, b+1568, b+1552)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto k
aA:
	if z&4398046511104 != 0 {
		bA = b + 3264
		*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto j
ca:
	lU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lX
	Fn1160(m, b+3264, b+1632, b+1616)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lZ
	goto k
K:
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gg != 72 {
		goto cd
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gh = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n7))+12))
	if gh == 0 {
		goto ce
	}
	mk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mn
	Fn1867(m, b+3440, b+1264, 68168, 1095096)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = f
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = mp
	bB = *(*int32)(unsafe.Add(a, uint32(b)+3352))
	if bB != 72 {
		goto cf
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	v = base.I32_trunc_sat_f64_u(f)
cg:
	if 2147483646 < uint32(v) {
		goto ad
	}
	if base.F64_ne(f, base.F64_convert_i32_u(v)) != 0 {
		goto ad
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bD = base.I32_trunc_sat_f64_u(n8)
	aB = e + bD
	gj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(gj) <= uint32(v) {
		goto t
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(gk) <= uint32(v) {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	A = *(*int64)(unsafe.Add(a, uint32(e+gl+v<<3)))
	if A == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(A) {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = A
u:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dF
	no = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = no
	if base.I32_wrap_i64(dF) != 0 {
		goto ci
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(bD)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dG
	np = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = np
	Fn1040(m, b+3376, b+1152, v)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
ci:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nr
v:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nv = *(*int64)(unsafe.Add(a, uint32(l3)))
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nu
	Fn1159(m, b+3472, b+1136, b+1120, b+1104)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
cj:
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nz
	f = base.F64_add(f, float64(1))
	goto I
J:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mj
	ge = Fn1862(m, b+1504, b+1488)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge != -1 {
		goto aC
	}
	goto K
t:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = dE
	goto u
d:
	bJ = 72
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[127]))))
	aD = C * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[128])))
	gA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[129])))
	if uint32(gA) <= uint32(ac) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[128]))) = ac + bK
	gB = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*uint8)(unsafe.Add(a, uint32(gB+int32(uint32(ac)>>4)))) = uint8(bJ)
	I = ac
cl:
	ad = e + I
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ni
	bL = b + 976
	n = *(*float64)(unsafe.Add(a, uint32(bL)))
	dx = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	dy = dx + -1
	if 3 < uint64(dy) {
		goto w
	}
	switch base.I32_wrap_i64(dy) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto cm
	}
	dz = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dz) {
		goto cn
	}
	dA = dz
co:
	ak = dA
ae:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[71]))
	bP = gG + I
	*(*int32)(unsafe.Add(a, uint32(bP))) = 1
	if ak == 0 {
		goto cp
	}
	dC = ak
cq:
	*(*int64)(unsafe.Add(a, uint32(bP+gF)+16)) = dC
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	dD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(I)
	nj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nk = *(*int64)(unsafe.Add(a, uint32(l3)))
	nl = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nj
	Fn804(m, b+3264, b+960, b+944)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = nn
	goto cj
e:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dv
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = nd
	if base.I32_wrap_i64(dv) != 0 {
		goto cr
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bH)
	dw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dw
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ne
	Fn1040(m, b+3424, b+992, w)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
cr:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ng
	goto d
x:
	du = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = du
	goto e
cd:
	mY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = m1
	Fn1867(m, b+3312, b+1360, 68168, 1259328)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dt
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = m4
	Fn1160(m, b+3280, b+1344, b+1328)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	m8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = m7
	Fn1159(m, b+3264, b+1312, b+1296, b+1280)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nc
	f = base.F64_add(f, float64(1))
	goto I
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = f
	bF = *(*int32)(unsafe.Add(a, uint32(b)+3352))
	if bF != 72 {
		goto cs
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto af
	}
	w = base.I32_trunc_sat_f64_u(f)
ct:
	if 2147483646 < uint32(w) {
		goto ag
	}
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto ag
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bH = base.I32_trunc_sat_f64_u(n9)
	aC = e + bH
	gq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(gq) <= uint32(w) {
		goto x
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(gr) <= uint32(w) {
		goto x
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	B = *(*int64)(unsafe.Add(a, uint32(e+gs+w<<3)))
	if B == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(B) {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = B
	goto e
cf:
	if bB&-129 != 67 {
		goto cv
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mx
	Fn584(m, b+3264, b+1216, b+1200)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mz
	goto v
ac:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cw
	}
	bC = 0
cx:
	v = bC
	goto cg
cw:
	bC = -1
	goto cx
ad:
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mt
	Fn1160(m, b+3392, b+1184, b+1168)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto v
ch:
	if A&4398046511104 != 0 {
		bE = b + 3264
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto u
cv:
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mD
	Fn1160(m, b+3264, b+1248, b+1232)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mF
	goto v
cs:
	if bF&-129 != 67 {
		goto cy
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mP
	Fn584(m, b+3264, b+1056, b+1040)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mR
	goto d
af:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cz
	}
	bG = 0
cA:
	w = bG
	goto ct
cz:
	bG = -1
	goto cA
ag:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mJ
	Fn1160(m, b+3264, b+1024, b+1008)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mL
	goto d
cu:
	if B&4398046511104 != 0 {
		bI = b + 3264
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto e
cy:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mV
	Fn1160(m, b+3264, b+1088, b+1072)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mX
	goto d
ck:
	gC = Fn1760(m, bK, bJ)
	a = m.M
	I = gC
	goto cl
w:
	ak = dx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto ae
cm:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto w
	}
cB:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ah
	}
	bO = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cC:
	ak = base.I64_extend_i32_u(bO) | -2212217395085312
	goto ae
cn:
	dA = 9221120237041090560
	goto co
ah:
	gD = 0
	bM = Fn1738(m, gD, 4)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, _consts[71]))
	aE = bM + gE
	dB = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(n, float64(0))
	if uint64(dB) < 4294967296 {
		goto cD
	}
	bN = 2
cE:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bN
	bO = bM
	goto cC
cD:
	bN = 1
	goto cE
cp:
	dC = -2243003720663040
	goto cq
al:
	gT = Fn1760(m, bU, bS)
	a = m.M
	J = gT
	goto am
g:
	al = dJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto D
an:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
cF:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cG:
	al = base.I64_extend_i32_u(bY) | -2212217395085312
	goto D
ao:
	dM = 9221120237041090560
	goto ap
ai:
	gU = 0
	bW = Fn1738(m, gU, 4)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[71]))
	aG = bW + gV
	dN = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(o, float64(0))
	if uint64(dN) < 4294967296 {
		goto cH
	}
	bX = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bX
	bY = bW
	goto cG
cH:
	bX = 1
	goto cI
aq:
	dO = -2243003720663040
	goto ar
}
