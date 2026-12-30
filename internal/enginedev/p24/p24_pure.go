package p24

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p23"
	"unsafe"
)

func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k9, b, la, lb, J, c, lc, ld, le, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, lo, lp, lq, lr, l, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l6, l7, l8, l9, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI int32
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY int32
	var mZ, m0, m1, m2, m3, m4, m5, m6, k, g, m7, m8, m9, bL, na, nb int32
	var nc, bM, nd, ne, nf, bN, ng, nh, ni, bO, nj, nk, nl, bP, nm, nn int32
	var no, bQ, np, nq, nr, bR, ns, nt, nu, bS, nv, nw, nx, ny, bT, nz int32
	var nA, nB, bU, nC, bV, K, I, nD, nE, nF, bW, nG, i, d, nH, nI int32
	var nJ, bX, nK, nL, nM, bY, nN, nO, nP, nQ, j, f, nR, nS, nT, bZ int32
	var nU, nV, nW, nX, nY, b0, nZ, n0, n1, n2, n3, b1, n4, n5, n6, n7 int32
	var n8, n9, oa, ob, oc, od, oe, of, og, b2, oh, oi, oj, ok, ol, om int32
	var on, b3, oo, op, oq, or, b4, os, ot, ou, ov, b5, ow, ox, oy, oz int32
	var b6, oA, oB, oC, b7, oD, oE, oF, b8, oG, oH, oI, oJ, b9, oK, oL int32
	var oM, ca, oN, oO, oP, cb, oQ, oR, oS, oT, cc, oU, oV, oW, oX, oY int32
	var oZ, o0, o1, o2, o3, L, o4, cd, o5, ai, ce, cf, N, o6, cg, o7 int32
	var aj, ch, ci, O, o8, cj, o9, ak, ck, cl, P, pa, cm, pb, al, cn int32
	var co, Q, pc, cp, pd, am, cq, cr, R, pe, cs, pf, an, ct, cu, pg int32
	var ph, pi, cv, pj, pk, pl, cw, pm, pn, po, pp, pq, pr, ps, pt, pu int32
	var pv, pw, px, cx, py, pz, pA, pB, pC, pD, cy, pE, pF, pG, cz, pH int32
	var pI, pJ, pK, cA, pL, pM, pN, cB, pO, pP, pQ, cC, pR, pS, pT, pU int32
	var cD, pV, pW, pX, pY, cE, pZ, p0, p1, cF, p2, p3, p4, cG, p5, p6 int32
	var p7, p8, p9, S, qa, cH, qb, ao, cI, cJ, T, qc, cK, qd, ap, cL int32
	var cM, U, qe, cN, qf, aq, cO, cP, V, qg, cQ, qh, ar, cR, cS, W int32
	var qi, cT, qj, as, cU, cV, X, qk, cW, ql, at, cX, cY, qm, qn, qo int32
	var qp, Y, qq, cZ, qr, au, c0, c1, Z, qs, c2, qt, av, c3, c4, aa int32
	var qu, c5, qv, aw, c6, c7, ab, qw, c8, qx, ax, c9, da, ac, qy, db int32
	var qz, ay, dc, dd, ad, qA, de, qB, az, df, dg, ae, qC, dh, qD, aA int32
	var di, dj, af, qE, dk, qF, aB, dl, dm, qG, qH, qI, qJ, qK int32
	var e, dn, qL, qM, do, qN, qO, dp, dq, dr, ds, dt, qP, qQ, qR, qS int64
	var qT, du, dv, dw, dx, dy, qU, qV, qW, qX, qY, dz, dA, dB, qZ, q0 int64
	var q1, q2, q3, q4, q5, dC, q6, q7, dD, q8, q9, ra, dE, rb, rc, rd int64
	var re, rf, rg, rh, ri, rj, rk, dF, rl, aC, aD, dG, dH, rm, rn, dI int64
	var dJ, dK, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB int64
	var rC, rD, rE, rF, rG, dL, rH, rI, rJ, rK, rL, dM, rM, aE, aF, rN int64
	var rO, rP, rQ, dN, rR, rS, dO, rT, rU, dP, rV, rW, dQ, dR, aG, aH int64
	var rX, rY, rZ, r0, r1, r2, dS, dT, aI, aJ, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, sb, sc, sd, se, sf, sg, dU, sh, si, dV, sj, sk, dW, sl int64
	var sm, dX, dY, dZ, d0, sn, so, sp, sq, d1, d2, d3, d4, sr, ss, st int64
	var su, sv, sw, sx, sy, sz, sA, sB, sC, aK, sD, sE, sF, sG, sH, aL int64
	var aM, d5, d6, d7, d8, sI, sJ, sK, sL, sM, sN, d9, ea, eb, sO, sP int64
	var sQ, sR, sS, sT, sU, aN, aO, sV, sW, sX, sY, aP, sZ, s0, s1, s2 int64
	var s3, s4, s5, s6, aQ, s7, s8, s9, ec, ta, aR, aS, ed, ee, tb, tc int64
	var td, te, tf, tg, ef, eg, eh, th, ti, tj, ei, tk, tl, ej, tm, tn int64
	var ek, el, aT, aU, to, tp, tq, tr, ts, tt, em, en, aV, aW, tu, tv int64
	var tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, eo, tI, tJ, tK int64
	var tL, aX, aY, aZ, a0, ep, eq, tM, tN, tO, tP, er, es, et, tQ, tR int64
	var tS, eu, tT, tU, ev, tV, tW, ew, ex, a1, a2, tX, tY, tZ, t0, t1 int64
	var t2, ey, ez, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf int64
	var ug, uh, ui, eA, uj, uk, eB, ul, um, eC, un, uo, eD, eE, eF, eG int64
	var up, uq, ur, us, eH, eI, eJ, eK, ut, uu, uv, uw, ux, uy, uz, uA int64
	var uB, uC, uD, uE, uF, uG, eL, uH, uI, uJ, uK, uL, uM, eM, uN, a3 int64
	var a4, eN, eO, uO, uP, eP, eQ, eR, uQ, uR, uS, uT, uU, uV, uW, eS int64
	var uX, a5, a6, eT, eU, uY, uZ, eV, eW, eX, u0, u1, u2, u3, u4, eY int64
	var eZ, u5, u6, ag, u7, u8, u9, va, e0, vb, e1, e2, vc, vd, ve, vf int64
	var vg, vh, e3, vi, a7, a8, e4, e5, vj, vk, vl, vm, e6, e7, e8, vn int64
	var vo, vp, a9, e9, fa, fb, vq, vr, vs, vt, ba, vu, vv, vw, fc, vx int64
	var vy, vz, fd, fe, vA, vB, vC, vD, bb, bc, bd, be, ff, fg, vE, vF int64
	var vG, vH, vI, vJ, fh, fi, fj, vK, vL, vM, vN, vO, vP, vQ, vR, vS int64
	var bf, bg, bh, bi, fk, fl, vT, vU, vV, vW, vX, vY, fm, fn, fo, vZ int64
	var v0, v1, fp, fq, v2, v3, fr, fs, v4, v5, ft, fu, v6, v7, fv, fw int64
	var v8, v9, fx, fy, wa, wb, fz, fA, wc, wd, fB, fC, we, wf, fD, fE int64
	var wg, wh, fF, fG, wi, wj, fH, fI, wk, wl, fJ, fK, wm, wn, wo, wp int64
	var fL, fM, wq, wr, fN, fO, ws, wt, fP, fQ, wu, wv, fR, fS, ww, wx int64
	var fT, wy, wz, wA, wB, fU, fV, wC, wD, fW, fX, wE, wF, fY, fZ, wG int64
	var wH, f0, f1, wI, wJ, f2, f3, wK, wL, f4, f5, wM, wN, f6, f7, wO int64
	var wP, f8, f9, wQ, wR, ga, gb, wS, wT, gc, gd, wU, wV, ge, gf, wW int64
	var wX, gg, gh, wY, wZ, gi, gj, w0, w1, gk, gl, w2, w3, gm, gn, w4 int64
	var w5, gp, gq, w6, w7, gr, gs, w8, w9, gt, gu, xa, xb, gv, gw, xc int64
	var xd, gx, gy, xe, xf, gz, gA, xg, xh, gB, gC, xi, xj, gD, gE, xk int64
	var xl, gF, gG, xm, xn, gH, gI, xo, xp, gJ, gK, xq, xr, gL, gM, xs int64
	var xt, gN, gO, xu, xv, gP, gQ, xw, xx, gR, gS, xy, xz, gT, gU, xA int64
	var xB, gV, gW, xC, xD, gX, gY, xE, xF, gZ, g0, xG, xH, g1, g2, xI int64
	var xJ, g3, g4, xK, xL, g5, g6, xM, xN, g7, g8, xO, xP, g9, ha, xQ int64
	var xR, xS, xT, hb, hc, hd, ah, he, hf, hg, xU, xV, hh, xW, xX, xY int64
	var xZ, bj, bk, x0, x1, hi, hj, hk, hl, hm, hn, ho, hp, bl, x2, x3 int64
	var hq, hr, hs, ht, hu, bm, x4, x5, hv, hw, hx, hy, hz, bn, x6, x7 int64
	var hA, hB, hC, hD, hE, bo, x8, x9, hF, hG, hH, hI, hJ, bp, ya, yb int64
	var hK, hL, hM, hN, hO, bq, yc, yd, ye, yf, yg, yh, hP, hQ, yi, yj int64
	var hR, hS, yk, yl, hT, hU, ym, yn, hV, hW, yo, yp, hX, hY, yq, yr int64
	var hZ, h0, ys, yt, h1, h2, yu, yv, h3, h4, yw, yx, h5, h6, yy, yz int64
	var h7, h8, yA, yB, h9, ia, yC, yD, ib, ic, yE, yF, id, ie, yG, yH int64
	var ig, ih, yI, yJ, ii, ij, yK, yL, ik, il, yM, yN, im, in, yO, yP int64
	var io, ip, yQ, yR, iq, ir, yS, yT, is, it, yU, yV, iu, iv, yW, yX int64
	var iw, ix, yY, yZ, iy, iz, y0, y1, iA, iB, y2, y3, iC, iD, y4, y5 int64
	var iE, iF, y6, y7, iG, iH, y8, y9, iI, iJ, za, zb, zc, zd, br, bs int64
	var iK, iL, ze, zf, zg, zh, zi, zj, bt, iM, iN, iO, iP, iQ, iR, iS int64
	var bu, zk, zl, iT, iU, iV, iW, iX, bv, zm, zn, iY, iZ, i0, i1, i2 int64
	var bw, zo, zp, i3, i4, i5, i6, i7, bx, zq, zr, i8, i9, ja, jb, jc int64
	var by, zs, zt, jd, je, jf, jg, jh, bz, zu, zv, zw, zx, zy, zz, ji int64
	var jj, jk, zA, zB, zC, zD, zE, bA, bB, zF, zG, jl, jm, jn, jo, jp int64
	var jq, jr, js, bC, zH, zI, jt, ju, jv, jw, jx, bD, zJ, zK, jy, jz int64
	var jA, jB, jC, bE, zL, zM, jD, jE, jF, jG, jH, bF, zN, zO, jI, jJ int64
	var jK, jL, jM, bG, zP, zQ, jN, jO, jP, jQ, jR, bH, zR, zS, jS, jT int64
	var jU, jV, jW, bI, zT, zU, jX, jY, jZ, j0, j1, bJ, zV, zW, zX, zY int64
	var zZ, z0, j2, j3, j4, z1, z2, z3, j5, j6, j7, z4, z5, z6, j8, j9 int64
	var z7, z8, z9, Aa, Ab, Ac, ka, kb, kc, Ad, Ae, Af int64
	var Ag, h, kd, ke, Ah, Ai, Aj, kf, kg, Ak, kh, ki, Al, Am, kj, kk float64
	var An, Ao, Ap, kl, km, Aq, kn, ko, kp, kq, Ar, kr, ks, kt, ku, As float64
	var bK, kv, At, Au, Av, Aw, kw, kx, ky, kz, Ax, Ay, kA, kB, kC, kD float64
	var Az, kE, kF, kG, kH, AA, AB, AC, AD, AE, AF, AG, AH, AI, kI, kJ float64
	var AJ, AK, AL, AM, kK, n, kL, AN, AO, kM, kN, o, AP, kO, p, AQ float64
	var kP, q, AR, kQ, r, AS, kR, s, AT, kS, t, AU, kT, kU, u, AV float64
	var kV, v, AW, kW, w, AX, kX, x, AY, kY, y, AZ, kZ, z, A0, k0 float64
	var A1, A, A2, k1, B, A3, k2, C, A4, k3, D, A5, k4, E, A6, k5 float64
	var F, A7, k6, G, A8, k7, H, A9, k8, Ba, Bb, Bc float64
	k9 = m.G0
	b = k9 - 11408
	m.G0 = b
	if 33030144 <= uint32(b+9344) {
		goto v
	}
	la = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(la-(b+9344)) < 131073 {
		goto v
	}
	Fn1427(m, b+9344)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
v:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	c = J + l1
	Ag = *(*float64)(unsafe.Add(a, uint32(c)+1400))
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Ag
	h = base.F64_convert_i32_u(l1)
	if dn != 6 {
		goto br
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = qM
	Fn1927(m, b+9120, b+6912)
	a = m.M
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(do+-1) {
		goto bs
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	ke = float64(0)
	if base.F64_gt(kd, ke)|base.F64_lt(kd, ke) == 1 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Aj = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dz
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = q1
	Fn2464(m, b+11392, b+6800, b+6784, b+6768)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q3
bt:
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = q5
bu:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if 1 < uint64(dC+-1) {
		goto bv
	}
	kf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kg = float64(0)
	if base.F64_gt(kf, kg)|base.F64_lt(kf, kg) == 1 {
		goto y
	}
m:
	rd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = re
	Fn2480(m, b+9200, b+6688)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = rg
	lm = Fn3786(m, b+6672, 164920, 9)
	a = m.M
	if lm != 0 {
		goto bw
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ri
	ln = Fn3786(m, b+6656, 164936, 10)
	a = m.M
	if ln == 0 {
		goto bx
	}
bw:
	rj = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = rj
	rk = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = rk
	Fn3806(m, b+11392, b+6640, 84560, 1258424)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	Al = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Al
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = dF
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rl
	Fn3806(m, b+11392, b+6624, 84576, 1258496)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	dG = 4684907720401223680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = dG
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aC
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = rn
	Fn2464(m, b+11392, b+6608, b+6592, b+6576)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Am = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Am
	dJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = dJ
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dI
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = dK
	Fn2466(m, l0, b+6560, b+6544, b+6528)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
f:
	m.G0 = b + 11408
	return
a:
	return
br:
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = du
	Fn3806(m, b+9232, b+6992, 84024, 1680776)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = h
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dx
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Ai = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dw
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dy
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qY
	Fn2469(m, b+9312, b+6976, b+6960, b+6944, b+6928)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto bu
w:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = dp
	Fn3806(m, b+9264, b+6880, 84024, 1258352)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ds
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Ah = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = dr
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dt
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = qT
	Fn2469(m, b+9296, b+6864, b+6848, b+6832, b+6816)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto bt
bs:
	if do == 0 {
		goto x
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = qO
	lc = Fn3680(m, b+6896)
	a = m.M
	if lc == 0 {
		goto x
	}
	goto w
y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Ak = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dD
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = ra
	Fn2471(m, b+9104, b+6736, b+6720)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if 1 < uint64(dE+-1) {
		goto by
	}
	kh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	ki = float64(0)
	if base.F64_gt(kh, ki)|base.F64_lt(kh, ki) != 1 {
		goto m
	}
bz:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
bv:
	if dC == 0 {
		goto m
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = q7
	li = Fn3680(m, b+6752)
	a = m.M
	if li == 0 {
		goto m
	}
	goto y
by:
	if dE == 0 {
		goto m
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = rc
	lk = Fn3680(m, b+6704)
	a = m.M
	if lk == 0 {
		goto m
	}
	goto bz
bx:
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l != 33 {
		goto bA
	}
	rr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = rs
	Fn1896(m, b+9056, b+6512)
	a = m.M
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ru
	ls = Fn3786(m, b+6496, 26696, 8)
	a = m.M
	kk = base.F64_convert_i32_s(ls)
bB:
	if base.F64_eq(kk, float64(0)) != 0 {
		goto n
	}
	rv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = rw
	lt = Fn3786(m, b+6480, 120928, 4)
	a = m.M
	if lt == 0 {
		goto bC
	}
	rx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = ry
	lu = Fn3786(m, b+6464, 101344, 6)
	a = m.M
	if lu != 0 {
		goto z
	}
bC:
	rz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = rA
	lv = Fn3786(m, b+6448, 46760, 5)
	a = m.M
	if lv == 0 {
		goto bD
	}
	rB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = rC
	lw = Fn3786(m, b+6432, 120952, 10)
	a = m.M
	if lw != 0 {
		goto z
	}
bD:
	rD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = rE
	lx = Fn3786(m, b+6416, 101704, 6)
	a = m.M
	if lx == 0 {
		goto n
	}
	rF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = rG
	ly = Fn3786(m, b+6400, 120952, 10)
	a = m.M
	if ly == 0 {
		goto n
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
bA:
	if l == 6 {
		goto bE
	}
	kj = float64(0)
bF:
	kk = kj
	goto bB
bE:
	kj = float64(1)
	goto bF
n:
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if dL == 0 {
		goto A
	}
	if dL != 7 {
		goto bG
	}
	An = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(An) == 0 {
		goto A
	}
bG:
	rH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = rI
	Fn3806(m, b+11392, b+6384, 164856, 1258568)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	Ao = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = rJ
	*(*float64)(unsafe.Add(a, uint32(l2))) = Ao
	rK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = rL
	Fn3806(m, b+11392, b+6368, 164824, 1258640)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	Ap = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Ap
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dM
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = rM
	Fn3806(m, b+11392, b+6352, 84000, 1680848)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aF
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = aE
	rP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = rQ
	Fn2464(m, b+9328, b+6336, b+6320, b+6304)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if 1 < uint64(dN+-1) {
		goto bH
	}
	kl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	km = float64(0)
	if base.F64_gt(kl, km)|base.F64_lt(kl, km) == 1 {
		goto B
	}
C:
	sR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = sU
	Fn3806(m, b+11392, b+6272, 84000, 1680920)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = aN
	sV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = sY
	Fn2464(m, b+11392, b+6256, b+6240, b+6224)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bK
	if 1 < uint64(aP+-1) {
		goto bI
	}
	kv = float64(0)
	if base.F64_gt(bK, kv)|base.F64_lt(bK, kv) == 1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 0
bJ:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aQ
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = s7
	if aQ == 0 {
		goto F
	}
	if aQ != 7 {
		goto bK
	}
	At = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(At) == 0 {
		goto F
	}
bK:
	s8 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = s8
	s9 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = s9
	Fn3806(m, b+11392, b+6160, 84560, 1258712)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	Au = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Au
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ec
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = ta
	Fn3806(m, b+11392, b+6144, 84576, 1258784)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aS
	ed = 4684913767715176448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aR
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = tc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = ed
	td = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = td
	te = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = tg
	Fn3633(m, b+11392, b+6128, b+6112, b+6096, b+6080, b+6064)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Av = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Av
	eg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = eg
	eh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ef
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = eh
	Fn2466(m, l0, b+6048, b+6032, b+6016)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto f
k:
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = eu
	Ay = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Ay
	if eu != 9 {
		goto bL
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = tU
	Fn1927(m, b+8896, b+5024)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if 1 < uint64(ev+-1) {
		goto bM
	}
	kA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	kB = float64(0)
	if base.F64_gt(kA, kB)|base.F64_lt(kA, kB) == 1 {
		goto G
	}
H:
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = ue
	Fn1999(m, b+11392, b+4928, b+4912)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ug
bN:
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ui
bO:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if 1 < uint64(eA+-1) {
		goto bP
	}
	kC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kD = float64(0)
	if base.F64_gt(kC, kD)|base.F64_lt(kC, kD) != 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
A:
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2096)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dO
	Aq = *(*float64)(unsafe.Add(a, uint32(c)+2088))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Aq
	if dO != 9 {
		goto bQ
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = rU
	Fn1927(m, b+8960, b+5584)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if 1 < uint64(dP+-1) {
		goto bR
	}
	kn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	ko = float64(0)
	if base.F64_gt(kn, ko)|base.F64_lt(kn, ko) == 1 {
		goto I
	}
J:
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = sc
	Fn1999(m, b+11392, b+5488, b+5472)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = se
bS:
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sg
bT:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if 1 < uint64(dU+-1) {
		goto bU
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kq = float64(0)
	if base.F64_gt(kp, kq)|base.F64_lt(kp, kq) != 1 {
		goto k
	}
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dV
	Ar = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ar
	if dV != 9 {
		goto bW
	}
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = sk
	Fn1927(m, b+8944, b+5376)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if 1 < uint64(dW+-1) {
		goto bX
	}
	kr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	ks = float64(0)
	if base.F64_gt(kr, ks)|base.F64_lt(kr, ks) == 1 {
		goto K
	}
L:
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = sA
	Fn1999(m, b+9248, b+5280, b+5264)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
bY:
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sC
bZ:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aK
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sD
	if 1 < uint64(aK+-1) {
		goto b0
	}
	kt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ku = float64(0)
	if base.F64_gt(kt, ku)|base.F64_lt(kt, ku) == 1 {
		goto M
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	As = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = As
	ea = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = ea
	eb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = d9
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	sQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = sP
	Fn2466(m, l0, b+5136, b+5120, b+5104)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto f
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
bH:
	if dN == 0 {
		goto C
	}
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = rS
	lD = Fn3680(m, b+6288)
	a = m.M
	if lD == 0 {
		goto C
	}
	goto B
bQ:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = dS
	Fn3806(m, b+11392, b+5648, 135328, 1681064)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aI
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = aI
	r5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = r6
	Fn2464(m, b+11392, b+5632, b+5616, b+5600)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r8
	goto bT
I:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = dQ
	Fn3806(m, b+11392, b+5552, 135328, 1259072)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = aG
	rZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = r0
	Fn2464(m, b+11392, b+5536, b+5520, b+5504)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = r2
	goto bS
bR:
	if dP == 0 {
		goto J
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = rW
	lE = Fn3680(m, b+5568)
	a = m.M
	if lE == 0 {
		goto J
	}
	goto I
bU:
	if dU == 0 {
		goto k
	}
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = si
	lK = Fn3680(m, b+5456)
	a = m.M
	if lK == 0 {
		goto k
	}
	goto bV
bW:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = d1
	Fn3806(m, b+9168, b+5440, 135328, 1681136)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = d3
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = st
	su = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = su
	Fn2464(m, b+11392, b+5424, b+5408, b+5392)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = sw
	goto bZ
K:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = dX
	Fn3806(m, b+9216, b+5344, 135328, 1259144)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = d0
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = sq
	Fn2464(m, b+9248, b+5328, b+5312, b+5296)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto bY
bX:
	if dW == 0 {
		goto L
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = sm
	lL = Fn3680(m, b+5360)
	a = m.M
	if lL == 0 {
		goto L
	}
	goto K
M:
	sG = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = sG
	sH = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = sH
	Fn3806(m, b+11392, b+5232, 84560, 1259216)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aL
	Fn3806(m, b+9184, b+5216, 84576, 1259288)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d6
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = d7
	d8 = 4684918165761687552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = d5
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = sL
	Fn2469(m, b+11392, b+5200, b+5184, b+5168, b+5152)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sN
	goto q
b0:
	if aK == 0 {
		goto q
	}
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = sF
	lR = Fn3680(m, b+5248)
	a = m.M
	if lR == 0 {
		goto q
	}
	goto M
D:
	s1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = s4
	Fn2471(m, b+11392, b+6192, b+6176)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = s6
	goto bJ
bI:
	if aP == 0 {
		goto E
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = s0
	lY = Fn3680(m, b+6208)
	a = m.M
	if lY == 0 {
		goto E
	}
	goto D
F:
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2096)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ei
	Aw = *(*float64)(unsafe.Add(a, uint32(c)+2088))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Aw
	if ei != 9 {
		goto b1
	}
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = tl
	Fn1927(m, b+9008, b+5936)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	if 1 < uint64(ej+-1) {
		goto b2
	}
	kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	kx = float64(0)
	if base.F64_gt(kw, kx)|base.F64_lt(kw, kx) == 1 {
		goto N
	}
O:
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = tD
	Fn1999(m, b+11392, b+5840, b+5824)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tF
b3:
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tH
b4:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if 1 < uint64(eo+-1) {
		goto b5
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kz = float64(0)
	if base.F64_gt(ky, kz)|base.F64_lt(ky, kz) == 1 {
		goto P
	}
	goto k
b1:
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = em
	Fn3806(m, b+11392, b+6000, 135328, 1680992)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aV
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = tv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = aV
	tw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = tx
	Fn2464(m, b+11392, b+5984, b+5968, b+5952)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = tz
	goto b4
N:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = ek
	Fn3806(m, b+11392, b+5904, 135328, 1258856)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aT
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = tp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = aT
	tq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = tr
	Fn2464(m, b+11392, b+5888, b+5872, b+5856)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tt
	goto b3
b2:
	if ej == 0 {
		goto O
	}
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = tn
	ma = Fn3680(m, b+5920)
	a = m.M
	if ma == 0 {
		goto O
	}
	goto N
P:
	tK = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = tK
	tL = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = tL
	Fn3806(m, b+11392, b+5792, 84560, 1258928)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = aX
	Fn3806(m, b+11392, b+5776, 84576, 1259000)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a0
	ep = 4684915966738432000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = ep
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = aZ
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = ep
	tO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = tP
	Fn2469(m, b+11392, b+5760, b+5744, b+5728, b+5712)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h
	er = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Ax = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Ax
	es = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = es
	et = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = er
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = tS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = et
	Fn2466(m, l0, b+5696, b+5680, b+5664)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto f
b5:
	if eo == 0 {
		goto k
	}
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = tJ
	mg = Fn3680(m, b+5808)
	a = m.M
	if mg == 0 {
		goto k
	}
	goto P
bL:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = ey
	Fn3806(m, b+9136, b+5088, 135328, 1681208)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = t8
	Fn2464(m, b+11392, b+5072, b+5056, b+5040)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ua
	goto bO
G:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = ew
	Fn3806(m, b+11392, b+4992, 135328, 1259360)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a1
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = a1
	tZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = t0
	Fn2464(m, b+11392, b+4976, b+4960, b+4944)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t2
	goto bN
bM:
	if ev == 0 {
		goto H
	}
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = tW
	ml = Fn3680(m, b+5008)
	a = m.M
	if ml == 0 {
		goto H
	}
	goto G
r:
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = uK
	mz = Fn3786(m, b+4672, 125528, 9)
	a = m.M
	if mz == 0 {
		goto b6
	}
	uL = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = uL
	uM = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = uM
	Fn3806(m, b+11392, b+4656, 84560, 1259504)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	AA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AA
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = eM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = uN
	Fn3806(m, b+11392, b+4640, 84576, 1259576)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a4
	eN = 4684922288930291712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = eN
	eO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = a3
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = uP
	Fn2464(m, b+11392, b+4624, b+4608, b+4592)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	AB = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = AB
	eQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = eQ
	eR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = eR
	Fn2466(m, l0, b+4576, b+4560, b+4544)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto f
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = eB
	Az = *(*float64)(unsafe.Add(a, uint32(c)+2136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Az
	if eB != 9 {
		goto b7
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = um
	Fn1927(m, b+8880, b+4816)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	if 1 < uint64(eC+-1) {
		goto b8
	}
	kE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	kF = float64(0)
	if base.F64_gt(kE, kF)|base.F64_lt(kE, kF) == 1 {
		goto Q
	}
R:
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = uC
	Fn1999(m, b+11392, b+4720, b+4704)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = uE
b9:
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uG
ca:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if 1 < uint64(eL+-1) {
		goto cb
	}
	kG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	kH = float64(0)
	if base.F64_gt(kG, kH)|base.F64_lt(kG, kH) == 1 {
		goto p
	}
	goto r
bP:
	if eA == 0 {
		goto o
	}
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = uk
	mr = Fn3680(m, b+4896)
	a = m.M
	if mr != 0 {
		goto p
	}
	goto o
b7:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = eH
	Fn3806(m, b+11392, b+4880, 135328, 1681280)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = eJ
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = uw
	Fn2464(m, b+11392, b+4864, b+4848, b+4832)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uy
	goto ca
Q:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = eD
	Fn3806(m, b+9216, b+4784, 135328, 1259432)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = eG
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = ur
	us = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = us
	Fn2464(m, b+9248, b+4768, b+4752, b+4736)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto b9
b8:
	if eC == 0 {
		goto R
	}
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = uo
	ms = Fn3680(m, b+4800)
	a = m.M
	if ms == 0 {
		goto R
	}
	goto Q
cb:
	if eL == 0 {
		goto r
	}
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = uI
	my = Fn3680(m, b+4688)
	a = m.M
	if my == 0 {
		goto r
	}
	goto p
b6:
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = uU
	mE = Fn3786(m, b+4528, 165512, 4)
	a = m.M
	if mE == 0 {
		goto cc
	}
	uV = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = uV
	uW = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = uW
	Fn3806(m, b+11392, b+4512, 84560, 1259648)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	AC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AC
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = eS
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = uX
	Fn3806(m, b+11392, b+4496, 84576, 1259720)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a6
	eT = 4684927236732616704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = eT
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = a5
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = uZ
	Fn2464(m, b+11392, b+4480, b+4464, b+4448)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	AD = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = AD
	eW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = eW
	eX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eV
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = u2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = eX
	Fn2466(m, l0, b+4432, b+4416, b+4400)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto f
cc:
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = u4
	mJ = Fn3786(m, b+4384, 121160, 2)
	a = m.M
	if mJ == 0 {
		goto s
	}
	eY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = eY
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = eY
	u5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = u6
	mK = Fn3804(m, b+4368, b+4352)
	a = m.M
	if mK != 0 {
		goto s
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = ag
	u7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = u8
	mL = Fn3804(m, b+4336, b+4320)
	a = m.M
	if mL != 0 {
		goto s
	}
	if l&-129 == 67 {
		goto t
	}
	u9 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = u9
	va = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = va
	Fn3806(m, b+11392, b+4304, 84560, 1259792)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	AE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AE
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = e0
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = vb
	Fn3806(m, b+11392, b+4288, 84576, 1259864)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e1
	switch l {
	case 0:
		goto cd
	case 1:
		goto ce
	case 2:
		goto cf
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32:
		goto cg
	case 5:
		goto ch
	case 6:
		goto ci
	case 33:
		goto cj
	default:
	}
	if l == 195 {
		goto ck
	}
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4673071752606121984
j:
	j8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = j8
	j9 = 4684931085023313920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = j9
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = Aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = j8
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = Ac
	Fn2469(m, b+11392, b+4256, b+4240, b+4224, b+4208)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	ka = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Bc = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Bc
	kb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = kb
	kc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ka
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = Af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = kc
	Fn2466(m, l0, b+4192, b+4176, b+4160)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	goto f
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4658498825491578880
	goto j
t:
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2160)))
	AI = *(*float64)(unsafe.Add(a, uint32(c)+2152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a9
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = e9
	Fn3806(m, b+11392, b+4128, 84000, 1681352)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = fa
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = vt
	Fn2464(m, b+11392, b+4112, b+4096, b+4080)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ba
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vu
	if 1 < uint64(ba+-1) {
		goto cl
	}
	kI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	kJ = float64(0)
	if base.F64_gt(kI, kJ)|base.F64_lt(kI, kJ) == 1 {
		goto S
	}
T:
	vN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = vQ
	m2 = Fn3804(m, b+3824, b+3808)
	a = m.M
	if m2 != 0 {
		goto U
	}
	vR = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = vR
	vS = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vS
	Fn3806(m, b+11392, b+288, 84560, 1260224)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	Fn3806(m, b+11392, b+272, 84576, 1260296)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bi
	fk = 4684939881116336128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = fk
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fk
	vV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vY
	Fn3633(m, b+11392, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	AL = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = AL
	fn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = fn
	fo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fm
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fo
	Fn2466(m, l0, b+176, b+160, b+144)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto f
s:
	if l != 1 {
		goto t
	}
	ve = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = vf
	Fn2013(m, b+11392, b+4144)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	AF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if base.F64_eq(AF, float64(0)) != 0 {
		goto t
	}
	vg = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vg
	vh = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vh
	Fn3806(m, b+11392, b+128, 84560, 1259936)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	AG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AG
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e3
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vi
	Fn3806(m, b+11392, b+112, 84576, 1260008)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a8
	e4 = 4684934658436104192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = e4
	e5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	vl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vm
	Fn2469(m, b+11392, b+96, b+80, b+64, b+48)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	AH = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = AH
	e7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = e7
	e8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e6
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = vp
	*(*int64)(unsafe.Add(a, uint32(b))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e8
	Fn2466(m, l0, b+32, b+16, b)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto f
cj:
	vc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = vd
	Fn1896(m, b+9280, b+4272)
	a = m.M
	goto j
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4680518744861048832
	goto j
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4673067354559610880
	goto j
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4647925921678884864
	goto j
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4680517645349421056
	goto j
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4641803840935428096
	goto j
U:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k|128 != 195 {
		goto g
	}
	AM = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = J + base.I32_trunc_sat_f64_u(AM)
	m7 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch m7 + -3 {
	case 0:
		goto cm
	default:
	case 2:
		goto cn
	case 5:
		goto co
	case 6:
		goto cp
	case 8:
		goto cq
	case 9:
		goto cr
	case 11:
		goto cs
	case 20:
		goto ct
	case 21:
		goto cu
	case 27:
		goto cv
	}
g:
	switch l {
	case 0:
		goto cw
	case 1:
		n = float64(216)
		goto l
	case 2:
		goto cx
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto cy
	case 5:
		goto cz
	case 6:
		goto cA
	case 33:
		goto cB
	case 67:
		goto V
	default:
	}
	if l == 195 {
		goto V
	}
cy:
	n = float64(26712)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	K = 1
	kL = n
cC:
	I = J + base.I32_trunc_sat_f64_u(kL)
	nD = *(*int32)(unsafe.Add(a, uint32(I)))
	switch nD + -6 {
	case 0:
		goto cD
	case 1:
		goto cE
	case 2:
		goto cF
	default:
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2160)))
	AJ = *(*float64)(unsafe.Add(a, uint32(c)+2152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = AJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = fc
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = vz
	Fn2471(m, b+11392, b+4048, b+4032)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fd
	vA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = vB
	mX = Fn3804(m, b+4016, b+4000)
	a = m.M
	if mX != 0 {
		goto U
	}
	vC = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = vC
	vD = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = vD
	Fn3806(m, b+11392, b+3984, 84560, 1260080)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bb
	Fn3806(m, b+11392, b+3968, 84576, 1260152)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = be
	ff = 4684937956970987520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bd
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = vF
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ff
	vG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = vJ
	Fn3633(m, b+11392, b+3952, b+3936, b+3920, b+3904, b+3888)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	AK = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = AK
	fi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = fi
	fj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fh
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = vM
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = vL
	Fn2466(m, l0, b+3872, b+3856, b+3840)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto f
cl:
	if ba == 0 {
		goto T
	}
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = vw
	mV = Fn3680(m, b+4064)
	a = m.M
	if mV == 0 {
		goto T
	}
	goto S
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
cq:
	if k != 195 {
		goto cG
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bU = nA
cH:
	if bU != 116 {
		goto g
	}
	fJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = fJ
	fK = 4684380504575705088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = fK
	wm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = wn
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = fJ
	nC = Fn3787(m, b+3792, b+3776)
	a = m.M
	if nC == 0 {
		goto g
	}
	goto W
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
cm:
	if k != 195 {
		goto cI
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bT = nx
cJ:
	if bT != 114 {
		goto g
	}
	fH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = fH
	fI = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = fI
	wk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = fH
	nz = Fn3787(m, b+3760, b+3744)
	a = m.M
	if nz == 0 {
		goto g
	}
	goto i
cp:
	if k != 195 {
		goto cK
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bS = nt
cL:
	if bS != 105 {
		goto g
	}
	fD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = fD
	fE = 4683060265988653056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = fE
	wg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = wh
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fD
	nv = Fn3787(m, b+3728, b+3712)
	a = m.M
	if nv != 0 {
		goto i
	}
	fF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = fF
	fG = 4684378855308263424
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = fG
	wi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = wj
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = fF
	nw = Fn3787(m, b+3696, b+3680)
	a = m.M
	if nw != 0 {
		goto W
	}
	goto g
cs:
	if k != 195 {
		goto cM
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bR = nq
cN:
	if bR != 100 {
		goto g
	}
	fB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = fB
	fC = 4683033327953772544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = fC
	we = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = wf
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fB
	ns = Fn3787(m, b+3664, b+3648)
	a = m.M
	if ns == 0 {
		goto g
	}
	goto i
cr:
	if k != 195 {
		goto cO
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bQ = nn
cP:
	if bQ != 100 {
		goto g
	}
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = fz
	fA = 4681763392023691264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = fA
	wc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = wd
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fz
	np = Fn3787(m, b+3632, b+3616)
	a = m.M
	if np == 0 {
		goto g
	}
	goto i
cu:
	if k != 195 {
		goto cQ
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bP = nk
cR:
	if bP != 115 {
		goto g
	}
	fx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = fx
	fy = 4683270272709558272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = fy
	wa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = wb
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fx
	nm = Fn3787(m, b+3600, b+3584)
	a = m.M
	if nm == 0 {
		goto g
	}
	goto i
cv:
	if k != 195 {
		goto cS
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bO = nh
cT:
	if bO != 115 {
		goto g
	}
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = fv
	fw = 4683267523930488832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = fw
	v8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = v9
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = fv
	nj = Fn3787(m, b+3568, b+3552)
	a = m.M
	if nj == 0 {
		goto g
	}
	goto i
cn:
	if k != 195 {
		goto cU
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bN = ne
cV:
	if bN != 115 {
		goto g
	}
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = ft
	fu = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = fu
	v6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = v7
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ft
	ng = Fn3787(m, b+3536, b+3520)
	a = m.M
	if ng == 0 {
		goto g
	}
	goto i
co:
	if k != 195 {
		goto cW
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bM = nb
cX:
	if bM != 99 {
		goto g
	}
	fr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = fr
	fs = 4680971193895878656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = fs
	v4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = v5
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fr
	nd = Fn3787(m, b+3504, b+3488)
	a = m.M
	if nd == 0 {
		goto g
	}
	goto i
ct:
	if k != 195 {
		goto cY
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bL = m8
cZ:
	if bL != 100 {
		goto g
	}
	fp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = fp
	fq = 4683030029418889216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = fq
	v2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = v3
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fp
	na = Fn3787(m, b+3472, b+3456)
	a = m.M
	if na == 0 {
		goto g
	}
	goto i
cY:
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bL = m9
	goto cZ
cW:
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bM = nc
	goto cX
cU:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bN = nf
	goto cV
cS:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bO = ni
	goto cT
cQ:
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bP = nl
	goto cR
cO:
	no = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bQ = no
	goto cP
cM:
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bR = nr
	goto cN
cK:
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bS = nu
	goto cL
cI:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bT = ny
	goto cJ
cG:
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bU = nB
	goto cH
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	j5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Bb = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Bb
	j6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = j6
	j7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j5
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = z6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = z5
	Fn2466(m, b+11392, b+2160, b+2144, b+2128)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	Ba = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ba
	j3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = j3
	j4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j2
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z2
	Fn2466(m, l0, b+336, b+320, b+304)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto f
u:
	zD = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = zD
	zE = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = zE
	Fn3806(m, b+11392, b+544, 84560, 1260512)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	Fn3806(m, b+9280, b+528, 84576, 1260584)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = zG
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = jl
	jm = 4684953899889590272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = jm
	jn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jn
	Y = b + 512
	jo = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	jp = jo + -1
	if 3 < uint64(jp) {
		goto Z
	}
	switch base.I32_wrap_i64(jp) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto c0
	}
	jq = *(*int64)(unsafe.Add(a, uint32(Y)))
	if 18444492273895866367 < uint64(jq) {
		goto c1
	}
	jr = jq
c2:
	bC = jr
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = bC
	zH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = zI
	Z = b + 496
	jt = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	ju = jt + -1
	if 3 < uint64(ju) {
		goto ab
	}
	switch base.I32_wrap_i64(ju) {
	default:
	case 1, 2:
		goto ab
	case 3:
		goto c3
	}
	jv = *(*int64)(unsafe.Add(a, uint32(Z)))
	if 18444492273895866367 < uint64(jv) {
		goto c4
	}
	jw = jv
c5:
	bD = jw
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = bD
	zJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = zK
	aa = b + 480
	jy = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	jz = jy + -1
	if 3 < uint64(jz) {
		goto ad
	}
	switch base.I32_wrap_i64(jz) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto c6
	}
	jA = *(*int64)(unsafe.Add(a, uint32(aa)))
	if 18444492273895866367 < uint64(jA) {
		goto c7
	}
	jB = jA
c8:
	bE = jB
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = bE
	zL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = zM
	ab = b + 464
	jD = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	jE = jD + -1
	if 3 < uint64(jE) {
		goto af
	}
	switch base.I32_wrap_i64(jE) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto c9
	}
	jF = *(*int64)(unsafe.Add(a, uint32(ab)))
	if 18444492273895866367 < uint64(jF) {
		goto da
	}
	jG = jF
db:
	bF = jG
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = bF
	zN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = zO
	ac = b + 448
	jI = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	jJ = jI + -1
	if 3 < uint64(jJ) {
		goto ah
	}
	switch base.I32_wrap_i64(jJ) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto dc
	}
	jK = *(*int64)(unsafe.Add(a, uint32(ac)))
	if 18444492273895866367 < uint64(jK) {
		goto dd
	}
	jL = jK
de:
	bG = jL
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = bG
	zP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = zQ
	ad = b + 432
	jN = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	jO = jN + -1
	if 3 < uint64(jO) {
		goto aj
	}
	switch base.I32_wrap_i64(jO) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto df
	}
	jP = *(*int64)(unsafe.Add(a, uint32(ad)))
	if 18444492273895866367 < uint64(jP) {
		goto dg
	}
	jQ = jP
dh:
	bH = jQ
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = bH
	zR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = zS
	ae = b + 416
	jS = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	jT = jS + -1
	if 3 < uint64(jT) {
		goto al
	}
	switch base.I32_wrap_i64(jT) {
	default:
	case 1, 2:
		goto al
	case 3:
		goto di
	}
	jU = *(*int64)(unsafe.Add(a, uint32(ae)))
	if 18444492273895866367 < uint64(jU) {
		goto dj
	}
	jV = jU
dk:
	bI = jV
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = bI
	zT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = zU
	af = b + 400
	jX = *(*int64)(unsafe.Add(a, uint32(af)+8))
	jY = jX + -1
	if 3 < uint64(jY) {
		goto an
	}
	switch base.I32_wrap_i64(jY) {
	default:
	case 1, 2:
		goto an
	case 3:
		goto dl
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(af)))
	if 18444492273895866367 < uint64(jZ) {
		goto dm
	}
	j0 = jZ
dn:
	bJ = j0
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = bJ
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z0
	Fn2513(m, b+11392, b+384, b+368, b+352, 8, b+7600)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto Y
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
V:
	n = float64(2856)
	goto l
cB:
	wo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = wp
	Fn1896(m, b+11392, b+3440)
	a = m.M
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fL
	kK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = kK
	bV = base.I32_wrap_i64(fL)
	if bV|128 != 195 {
		goto h
	}
	K = base.B2i32(bV == 195)
	kL = kK
	goto cC
cz:
	n = float64(84144)
	goto l
cA:
	n = float64(26696)
	goto l
cw:
	n = float64(536)
	goto l
cx:
	n = float64(84128)
	goto l
e:
	zc = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = zc
	zd = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = zd
	Fn3806(m, b+11392, b+2432, 84560, 1260656)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = br
	Fn3806(m, b+11392, b+2416, 84576, 1260728)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iK
	ze = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = zj
	p9 = Fn3786(m, b+2400, 568, 5)
	a = m.M
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bt
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = iM
	iN = 4684962970860519424
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bt
	if p9 != 0 {
		goto do
	}
	kU = float64(166704)
dp:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kU
	S = b + 2384
	iO = *(*int64)(unsafe.Add(a, uint32(S)+8))
	iP = iO + -1
	if 3 < uint64(iP) {
		goto ap
	}
	switch base.I32_wrap_i64(iP) {
	default:
	case 1, 2:
		goto ap
	case 3:
		goto dq
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(S)))
	if 18444492273895866367 < uint64(iQ) {
		goto dr
	}
	iR = iQ
ds:
	bu = iR
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = bu
	zk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = zl
	T = b + 2368
	iT = *(*int64)(unsafe.Add(a, uint32(T)+8))
	iU = iT + -1
	if 3 < uint64(iU) {
		goto ar
	}
	switch base.I32_wrap_i64(iU) {
	default:
	case 1, 2:
		goto ar
	case 3:
		goto dt
	}
	iV = *(*int64)(unsafe.Add(a, uint32(T)))
	if 18444492273895866367 < uint64(iV) {
		goto du
	}
	iW = iV
dv:
	bv = iW
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = bv
	zm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = zn
	U = b + 2352
	iY = *(*int64)(unsafe.Add(a, uint32(U)+8))
	iZ = iY + -1
	if 3 < uint64(iZ) {
		goto at
	}
	switch base.I32_wrap_i64(iZ) {
	default:
	case 1, 2:
		goto at
	case 3:
		goto dw
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(U)))
	if 18444492273895866367 < uint64(i0) {
		goto dx
	}
	i1 = i0
dy:
	bw = i1
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = bw
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = zp
	V = b + 2336
	i3 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	i4 = i3 + -1
	if 3 < uint64(i4) {
		goto av
	}
	switch base.I32_wrap_i64(i4) {
	default:
	case 1, 2:
		goto av
	case 3:
		goto dz
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(V)))
	if 18444492273895866367 < uint64(i5) {
		goto dA
	}
	i6 = i5
dB:
	bx = i6
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = bx
	zq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = zr
	W = b + 2320
	i8 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	i9 = i8 + -1
	if 3 < uint64(i9) {
		goto ax
	}
	switch base.I32_wrap_i64(i9) {
	default:
	case 1, 2:
		goto ax
	case 3:
		goto dC
	}
	ja = *(*int64)(unsafe.Add(a, uint32(W)))
	if 18444492273895866367 < uint64(ja) {
		goto dD
	}
	jb = ja
dE:
	by = jb
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = by
	zs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = zt
	X = b + 2304
	jd = *(*int64)(unsafe.Add(a, uint32(X)+8))
	je = jd + -1
	if 3 < uint64(je) {
		goto az
	}
	switch base.I32_wrap_i64(je) {
	default:
	case 1, 2:
		goto az
	case 3:
		goto dF
	}
	jf = *(*int64)(unsafe.Add(a, uint32(X)))
	if 18444492273895866367 < uint64(jf) {
		goto dG
	}
	jg = jf
dH:
	bz = jg
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = bz
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = zz
	Fn2513(m, b+11392, b+2288, b+2272, b+2256, 6, b+7040)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	A1 = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A1
	jj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ji
	jk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ji
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	zC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = zC
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = zB
	Fn2466(m, b+11392, b+2240, b+2224, b+2208)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto h
dI:
	iI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = iI
	iJ = 4683015735767728128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = iJ
	za = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = zb
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iI
	p6 = Fn3787(m, b+2464, b+2448)
	a = m.M
	if p6 == 0 {
		goto d
	}
	goto e
dJ:
	if j != 195 {
		goto dK
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cG = p3
dL:
	if cG != 105 {
		goto d
	}
	iG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = iG
	iH = 4683066313302605824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = iH
	y8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iG
	p5 = Fn3787(m, b+3328, b+3312)
	a = m.M
	if p5 != 0 {
		goto e
	}
	goto d
dM:
	if j != 195 {
		goto dN
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cF = p0
dO:
	if cF != 112 {
		goto d
	}
	iE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = iE
	iF = 4683089403046789120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = iF
	y6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = y7
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = iE
	p2 = Fn3787(m, b+3296, b+3280)
	a = m.M
	if p2 == 0 {
		goto d
	}
	goto e
dP:
	if j != 195 {
		goto dQ
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cE = pX
dR:
	if cE != 110 {
		goto d
	}
	iC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = iC
	iD = 4683084455244464128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = iD
	y4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = y5
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = iC
	pZ = Fn3787(m, b+3264, b+3248)
	a = m.M
	if pZ == 0 {
		goto d
	}
	goto e
dS:
	if j != 195 {
		goto dT
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cD = pT
dU:
	switch cD&65535 + -108 {
	case 0:
		goto dV
	default:
		goto d
	case 3:
		goto dW
	}
dX:
	if j != 195 {
		goto dY
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cC = pP
dZ:
	switch cC&65535 + -104 {
	case 0:
		goto d0
	default:
		goto d
	case 11:
		goto d1
	}
d2:
	if j != 195 {
		goto d3
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cB = pM
d4:
	if cB != 100 {
		goto d
	}
	is = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = is
	it = 4683039925023539200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = it
	yU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = yV
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = is
	pO = Fn3787(m, b+3104, b+3088)
	a = m.M
	if pO == 0 {
		goto d
	}
	goto e
d5:
	if j != 195 {
		goto d6
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cA = pJ
d7:
	if cA != 100 {
		goto d
	}
	iq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = iq
	ir = 4683037726000283648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = ir
	yS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = yT
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iq
	pL = Fn3787(m, b+3072, b+3056)
	a = m.M
	if pL == 0 {
		goto d
	}
	goto e
d8:
	if j != 195 {
		goto d9
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cz = pF
ea:
	switch cz&65535 + -99 {
	case 0:
		goto eb
	default:
		goto d
	case 3:
		goto ec
	}
ed:
	if j != 195 {
		goto ee
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cy = pC
ef:
	if cy != 97 {
		goto d
	}
	ik = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = ik
	il = 4682999792849125376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = il
	yM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = yN
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ik
	pE = Fn3787(m, b+2976, b+2960)
	a = m.M
	if pE == 0 {
		goto d
	}
	goto e
eg:
	if j != 195 {
		goto eh
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cx = pw
ei:
	switch cx&65535 + -97 {
	case 0:
		goto ej
	default:
		goto d
	case 3:
		goto ek
	case 8:
		goto el
	case 12:
		goto em
	}
en:
	if j != 195 {
		goto eo
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cw = pk
ep:
	switch cw&65535 + -97 {
	case 0:
		goto eq
	default:
		goto d
	case 2:
		goto er
	case 3:
		goto es
	case 12:
		goto et
	case 13:
		goto eu
	case 17:
		goto ev
	case 18:
		goto ew
	}
ex:
	if j != 195 {
		goto ey
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cv = ph
ez:
	switch cv&65535 + -99 {
	case 0:
		goto dI
	case 1:
		goto eA
	default:
		goto d
	}
b:
	xS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = xT
	Fn2480(m, b+11392, b+832)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hc
	hd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = hd
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = ah
	he = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hb
	Fn2467(m, b+11392, b+816, b+800, b+784)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hf
	oZ = Fn3786(m, b+768, 161416, 5)
	a = m.M
	if oZ != 0 {
		goto eB
	}
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = xV
	o0 = Fn3786(m, b+752, 161432, 5)
	a = m.M
	if o0 == 0 {
		goto eC
	}
eB:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
eD:
	g9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = g9
	ha = 4683006939674705920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = ha
	xQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = xR
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g9
	oW = Fn3787(m, b+864, b+848)
	a = m.M
	if oW != 0 {
		goto c
	}
	goto b
eE:
	if i != 195 {
		goto eF
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cc = oS
eG:
	switch cc&65535 + -108 {
	case 0:
		goto eH
	default:
		goto b
	case 3:
		goto eI
	}
eJ:
	if i != 195 {
		goto eK
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cb = oO
eL:
	switch cb&65535 + -104 {
	case 0:
		goto eM
	default:
		goto b
	case 11:
		goto eN
	}
eO:
	if i != 195 {
		goto eP
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ca = oL
eQ:
	if ca != 100 {
		goto b
	}
	gZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = gZ
	g0 = 4683039925023539200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = g0
	xG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = xH
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gZ
	oN = Fn3787(m, b+1952, b+1936)
	a = m.M
	if oN != 0 {
		goto c
	}
	goto b
eR:
	if i != 195 {
		goto eS
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b9 = oI
eT:
	if b9 != 100 {
		goto b
	}
	gX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = gX
	gY = 4683037726000283648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = gY
	xE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = xF
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gX
	oK = Fn3787(m, b+1920, b+1904)
	a = m.M
	if oK != 0 {
		goto c
	}
	goto b
eU:
	if i != 195 {
		goto eV
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b8 = oE
eW:
	switch b8&65535 + -99 {
	case 0:
		goto eX
	default:
		goto b
	case 3:
		goto eY
	}
eZ:
	if i != 195 {
		goto e0
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b7 = oB
e1:
	if b7 != 112 {
		goto b
	}
	gR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = gR
	gS = 4683230140535144448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = gS
	xy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = xz
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gR
	oD = Fn3787(m, b+1824, b+1808)
	a = m.M
	if oD != 0 {
		goto c
	}
	goto b
e2:
	if i != 195 {
		goto e3
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b6 = oy
e4:
	if b6 != 101 {
		goto b
	}
	gP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = gP
	gQ = 4683164719593291776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = gQ
	xw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = xx
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gP
	oA = Fn3787(m, b+1792, b+1776)
	a = m.M
	if oA != 0 {
		goto c
	}
	goto b
e5:
	if i != 195 {
		goto e6
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b5 = ou
e7:
	switch b5&65535 + -97 {
	case 0:
		goto e8
	default:
		goto b
	case 15:
		goto e9
	}
fa:
	if i != 195 {
		goto fb
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b4 = oq
fc:
	switch b4&65535 + -110 {
	case 0:
		goto fd
	default:
		goto b
	case 5:
		goto fe
	}
ff:
	if i != 195 {
		goto fg
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b3 = om
fh:
	switch b3&65535 + -97 {
	case 0:
		goto fi
	default:
		goto b
	case 2:
		goto fj
	}
fk:
	if i != 195 {
		goto fl
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b2 = of
fm:
	switch b2&65535 + -97 {
	case 0:
		goto fn
	default:
		goto b
	case 3:
		goto fo
	case 8:
		goto fp
	case 12:
		goto fq
	case 21:
		goto fr
	}
fs:
	if i != 195 {
		goto ft
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b1 = n2
fu:
	switch b1&65535 + -97 {
	case 0:
		goto fv
	default:
		goto b
	case 2:
		goto fw
	case 3:
		goto fx
	case 12:
		goto fy
	case 13:
		goto fz
	case 17:
		goto fA
	case 18:
		goto fB
	}
fC:
	if i != 195 {
		goto fD
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	b0 = nX
fE:
	switch b0&65535 + -99 {
	case 0:
		goto fF
	case 1:
		goto fG
	default:
		goto b
	}
fH:
	if i != 195 {
		goto fI
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bZ = nS
fJ:
	switch bZ&65535 + -97 {
	case 0:
		goto eD
	default:
		goto b
	case 3:
		goto fK
	case 5:
		goto fL
	case 8:
		goto fM
	}
cD:
	if K == 0 {
		goto fN
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bY = nL
fO:
	if bY != 115 {
		goto h
	}
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = fQ
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = wv
	fR = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = fQ
	nN = Fn3787(m, b+3424, b+3408)
	a = m.M
	if nN != 0 {
		goto X
	}
	fS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = fS
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = wx
	fT = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fS
	nO = Fn3787(m, b+3392, b+3376)
	a = m.M
	if nO == 0 {
		goto h
	}
	wy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = wz
	nP = Fn3786(m, b+3360, 568, 5)
	a = m.M
	if nP != 0 {
		goto fP
	}
	wA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = wB
	nQ = Fn3786(m, b+3344, 560, 4)
	a = m.M
	if nQ == 0 {
		goto h
	}
fP:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j|128 != 195 {
		goto d
	}
	AO = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = J + base.I32_trunc_sat_f64_u(AO)
	nR = *(*int32)(unsafe.Add(a, uint32(f)))
	switch nR + -4 {
	case 0:
		goto dS
	case 1:
		goto eg
	case 2:
		goto dX
	case 3:
		goto ex
	case 4:
		goto en
	case 5:
		goto dJ
	case 6:
		goto dP
	case 7:
		goto dM
	default:
		goto d
	case 10:
		goto d8
	case 11:
		goto ed
	case 17:
		goto d2
	case 19:
		goto d5
	}
cF:
	if K == 0 {
		goto fQ
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bX = nI
fR:
	if bX != 102 {
		goto h
	}
	fO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = fO
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = wt
	fP = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fO
	nK = Fn3787(m, b+2192, b+2176)
	a = m.M
	if nK == 0 {
		goto h
	}
	goto X
cE:
	if K == 0 {
		goto fS
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bW = nE
fT:
	if bW != 98 {
		goto h
	}
	fM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = fM
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = wr
	fN = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fM
	nG = Fn3787(m, b+2112, b+2096)
	a = m.M
	if nG == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i|128 != 195 {
		goto b
	}
	AN = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = J + base.I32_trunc_sat_f64_u(AN)
	nH = *(*int32)(unsafe.Add(a, uint32(d)))
	switch nH + -4 {
	case 0:
		goto eE
	case 1:
		goto fk
	case 2:
		goto eJ
	case 3:
		goto fC
	case 4:
		goto fs
	case 5:
		goto fH
	case 6:
		goto fa
	case 7:
		goto e5
	default:
		goto b
	case 9:
		goto eZ
	case 10:
		goto eU
	case 11:
		goto ff
	case 17:
		goto eO
	case 19:
		goto eR
	case 21:
		goto e2
	}
fS:
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	bW = nF
	goto fT
fQ:
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	bX = nJ
	goto fR
fN:
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	bY = nM
	goto fO
fI:
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bZ = nT
	goto fJ
fM:
	fY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = fY
	fZ = 4683066313302605824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = fZ
	wG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = wH
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fY
	nW = Fn3787(m, b+960, b+944)
	a = m.M
	if nW != 0 {
		goto c
	}
	goto b
fL:
	fW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = fW
	fX = 4683169667395616768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = fX
	wE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = wF
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fW
	nV = Fn3787(m, b+928, b+912)
	a = m.M
	if nV != 0 {
		goto c
	}
	goto b
fK:
	fU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = fU
	fV = 4683043223558422528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = fV
	wC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = wD
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fU
	nU = Fn3787(m, b+896, b+880)
	a = m.M
	if nU != 0 {
		goto c
	}
	goto b
fD:
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b0 = nY
	goto fE
fF:
	f2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = f2
	f3 = 4683015735767728128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = f3
	wK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = wL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f2
	n0 = Fn3787(m, b+1024, b+1008)
	a = m.M
	if n0 != 0 {
		goto c
	}
	f4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = f4
	f5 = 4683010238209589248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = f5
	wM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = wN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f4
	n1 = Fn3787(m, b+992, b+976)
	a = m.M
	if n1 != 0 {
		goto c
	}
	goto b
fG:
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = f0
	f1 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = f1
	wI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f0
	nZ = Fn3787(m, b+1056, b+1040)
	a = m.M
	if nZ != 0 {
		goto c
	}
	goto b
ft:
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b1 = n3
	goto fu
fx:
	gp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = gp
	gq = 4683036626488655872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = gq
	w6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = w7
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gp
	od = Fn3787(m, b+1280, b+1264)
	a = m.M
	if od != 0 {
		goto c
	}
	gr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = gr
	gs = 4683042124046794752
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = gs
	w8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w9
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gr
	oe = Fn3787(m, b+1248, b+1232)
	a = m.M
	if oe != 0 {
		goto c
	}
	goto b
fB:
	gk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = gk
	gl = 4683105345965391872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = gl
	w2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gk
	ob = Fn3787(m, b+1152, b+1136)
	a = m.M
	if ob != 0 {
		goto c
	}
	gm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = gm
	gn = 4683104246453764096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = gn
	w4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w5
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gm
	oc = Fn3787(m, b+1120, b+1104)
	a = m.M
	if oc != 0 {
		goto c
	}
	goto b
fA:
	ge = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = ge
	gf = 4683093801093300224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = gf
	wW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = wX
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ge
	n8 = Fn3787(m, b+1408, b+1392)
	a = m.M
	if n8 != 0 {
		goto c
	}
	gg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = gg
	gh = 4683095450360741888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = gh
	wY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = wZ
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gg
	n9 = Fn3787(m, b+1376, b+1360)
	a = m.M
	if n9 != 0 {
		goto c
	}
	gi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = gi
	gj = 4683096549872369664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = gj
	w0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = w1
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gi
	oa = Fn3787(m, b+1344, b+1328)
	a = m.M
	if oa != 0 {
		goto c
	}
	goto b
fz:
	gc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = gc
	gd = 4683083355732836352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = gd
	wU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gc
	n7 = Fn3787(m, b+1312, b+1296)
	a = m.M
	if n7 != 0 {
		goto c
	}
	goto b
fw:
	ga = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = ga
	gb = 4683025081616564224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = gb
	wS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = wT
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ga
	n6 = Fn3787(m, b+1216, b+1200)
	a = m.M
	if n6 != 0 {
		goto c
	}
	goto b
fv:
	f8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = f8
	f9 = 4683008039186333696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = f9
	wQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = wR
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f8
	n5 = Fn3787(m, b+1184, b+1168)
	a = m.M
	if n5 != 0 {
		goto c
	}
	goto b
fy:
	f6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = f6
	f7 = 4683081156709580800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = f7
	wO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = wP
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f6
	n4 = Fn3787(m, b+1088, b+1072)
	a = m.M
	if n4 != 0 {
		goto c
	}
	goto b
fl:
	og = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b2 = og
	goto fm
fp:
	gB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = gB
	gC = 4683059166477025280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = gC
	xi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = xj
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gB
	ol = Fn3787(m, b+1568, b+1552)
	a = m.M
	if ol != 0 {
		goto c
	}
	goto b
fo:
	gz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = gz
	gA = 4683034977221214208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = gA
	xg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = xh
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gz
	ok = Fn3787(m, b+1536, b+1520)
	a = m.M
	if ok != 0 {
		goto c
	}
	goto b
fn:
	gx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = gx
	gy = 4683001991872380928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = gy
	xe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = xf
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gx
	oj = Fn3787(m, b+1504, b+1488)
	a = m.M
	if oj != 0 {
		goto c
	}
	goto b
fr:
	gv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = gv
	gw = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = gw
	xc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = xd
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gv
	oi = Fn3787(m, b+1472, b+1456)
	a = m.M
	if oi != 0 {
		goto c
	}
	goto b
fq:
	gt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = gt
	gu = 4683082256221208576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = gu
	xa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = xb
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gt
	oh = Fn3787(m, b+1440, b+1424)
	a = m.M
	if oh != 0 {
		goto c
	}
	goto b
fg:
	on = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b3 = on
	goto fh
fi:
	gF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = gF
	gG = 4682999792849125376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = gG
	xm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = xn
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gF
	op = Fn3787(m, b+1632, b+1616)
	a = m.M
	if op != 0 {
		goto c
	}
	goto b
fj:
	gD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = gD
	gE = 4683022332837494784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = gE
	xk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = xl
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gD
	oo = Fn3787(m, b+1600, b+1584)
	a = m.M
	if oo != 0 {
		goto c
	}
	goto b
fb:
	or = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b4 = or
	goto fc
fd:
	gJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = gJ
	gK = 4683084455244464128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = gK
	xq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = xr
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gJ
	ot = Fn3787(m, b+1696, b+1680)
	a = m.M
	if ot != 0 {
		goto c
	}
	goto b
fe:
	gH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = gH
	gI = 4683109194256089088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = gI
	xo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = xp
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gH
	os = Fn3787(m, b+1664, b+1648)
	a = m.M
	if os != 0 {
		goto c
	}
	goto b
e6:
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b5 = ov
	goto e7
e9:
	gN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = gN
	gO = 4683089403046789120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = gO
	xu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = xv
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gN
	ox = Fn3787(m, b+1760, b+1744)
	a = m.M
	if ox != 0 {
		goto c
	}
	goto b
e8:
	gL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = gL
	gM = 4683133933267714048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = gM
	xs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gL
	ow = Fn3787(m, b+1728, b+1712)
	a = m.M
	if ow != 0 {
		goto c
	}
	goto b
e3:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b6 = oz
	goto e4
e0:
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b7 = oC
	goto e1
eV:
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b8 = oF
	goto eW
eY:
	gV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = gV
	gW = 4683050370384003072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = gW
	xC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = xD
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gV
	oH = Fn3787(m, b+1888, b+1872)
	a = m.M
	if oH != 0 {
		goto c
	}
	goto b
eX:
	gT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = gT
	gU = 4683028380151447552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = gU
	xA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = xB
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gT
	oG = Fn3787(m, b+1856, b+1840)
	a = m.M
	if oG != 0 {
		goto c
	}
	goto b
eS:
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	b9 = oJ
	goto eT
eP:
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ca = oM
	goto eQ
eK:
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	cb = oP
	goto eL
eN:
	g3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = g3
	g4 = 4683102047430508544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = g4
	xK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = xL
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g3
	oR = Fn3787(m, b+2016, b+2000)
	a = m.M
	if oR != 0 {
		goto c
	}
	goto b
eM:
	g1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = g1
	g2 = 4681728757407416320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = g2
	xI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = xJ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g1
	oQ = Fn3787(m, b+1984, b+1968)
	a = m.M
	if oQ != 0 {
		goto c
	}
	goto b
eF:
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	cc = oT
	goto eG
eI:
	g7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = g7
	g8 = 4683085554756091904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = g8
	xO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = xP
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g7
	oV = Fn3787(m, b+2080, b+2064)
	a = m.M
	if oV == 0 {
		goto b
	}
	goto c
eH:
	g5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = g5
	g6 = 4683073460128186368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = g6
	xM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = xN
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g5
	oU = Fn3787(m, b+2048, b+2032)
	a = m.M
	if oU != 0 {
		goto c
	}
	goto b
eC:
	hh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(hh+-1) {
		goto fU
	}
	kM = *(*float64)(unsafe.Add(a, uint32(l4)))
	kN = float64(0)
	if base.F64_gt(kM, kN)|base.F64_lt(kM, kN) != 1 {
		goto u
	}
fV:
	xY = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = xY
	xZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = xZ
	Fn3806(m, b+11392, b+720, 84560, 1260368)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bj
	Fn3806(m, b+9280, b+704, 84576, 1260440)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = x1
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = hi
	hj = 4684948677209358336
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = hj
	hk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hk
	L = b + 688
	hl = *(*int64)(unsafe.Add(a, uint32(L)+8))
	hm = hl + -1
	if 3 < uint64(hm) {
		goto aB
	}
	switch base.I32_wrap_i64(hm) {
	default:
	case 1, 2:
		goto aB
	case 3:
		goto fW
	}
	hn = *(*int64)(unsafe.Add(a, uint32(L)))
	if 18444492273895866367 < uint64(hn) {
		goto fX
	}
	ho = hn
fY:
	bl = ho
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = bl
	x2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x3
	N = b + 672
	hq = *(*int64)(unsafe.Add(a, uint32(N)+8))
	hr = hq + -1
	if 3 < uint64(hr) {
		goto aD
	}
	switch base.I32_wrap_i64(hr) {
	default:
	case 1, 2:
		goto aD
	case 3:
		goto fZ
	}
	hs = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18444492273895866367 < uint64(hs) {
		goto f0
	}
	ht = hs
f1:
	bm = ht
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = bm
	x4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x5
	O = b + 656
	hv = *(*int64)(unsafe.Add(a, uint32(O)+8))
	hw = hv + -1
	if 3 < uint64(hw) {
		goto aF
	}
	switch base.I32_wrap_i64(hw) {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto f2
	}
	hx = *(*int64)(unsafe.Add(a, uint32(O)))
	if 18444492273895866367 < uint64(hx) {
		goto f3
	}
	hy = hx
f4:
	bn = hy
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = bn
	x6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x7
	P = b + 640
	hA = *(*int64)(unsafe.Add(a, uint32(P)+8))
	hB = hA + -1
	if 3 < uint64(hB) {
		goto aH
	}
	switch base.I32_wrap_i64(hB) {
	default:
	case 1, 2:
		goto aH
	case 3:
		goto f5
	}
	hC = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18444492273895866367 < uint64(hC) {
		goto f6
	}
	hD = hC
f7:
	bo = hD
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = bo
	x8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x9
	Q = b + 624
	hF = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	hG = hF + -1
	if 3 < uint64(hG) {
		goto aJ
	}
	switch base.I32_wrap_i64(hG) {
	default:
	case 1, 2:
		goto aJ
	case 3:
		goto f8
	}
	hH = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18444492273895866367 < uint64(hH) {
		goto f9
	}
	hI = hH
ga:
	bp = hI
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = bp
	ya = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = yb
	R = b + 608
	hK = *(*int64)(unsafe.Add(a, uint32(R)+8))
	hL = hK + -1
	if 3 < uint64(hL) {
		goto aL
	}
	switch base.I32_wrap_i64(hL) {
	default:
	case 1, 2:
		goto aL
	case 3:
		goto gb
	}
	hM = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(hM) {
		goto gc
	}
	hN = hM
gd:
	bq = hN
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = bq
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = yh
	Fn2513(m, b+11392, b+592, b+576, b+560, 6, b+7696)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto Y
fU:
	if hh == 0 {
		goto u
	}
	xW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = xX
	o1 = Fn3680(m, b+736)
	a = m.M
	if o1 == 0 {
		goto u
	}
	goto fV
aN:
	bl = hl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kO)) | -2251799813685248
	goto aC
aB:
	AP = *(*float64)(unsafe.Add(a, uint32(L)))
	kO = AP
	goto aN
fW:
	o = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_ge(o, float64(0)) == 0 {
		goto ge
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		kO = o
		goto aN
	}
ge:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aO
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aO
	}
	cf = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
gf:
	bl = base.I64_extend_i32_u(cf) | -2212217395085312
	goto aC
fX:
	ho = 9221120237041090560
	goto fY
aO:
	o4 = 0
	cd = Fn3674(m, o4, 4)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = cd + o5
	hp = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = hp
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.F64_lt(o, float64(0))
	if uint64(hp) < 4294967296 {
		goto gg
	}
	ce = 2
gh:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ce
	cf = cd
	goto gf
gg:
	ce = 1
	goto gh
aP:
	bm = hq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kP)) | -2251799813685248
	goto aE
aD:
	AQ = *(*float64)(unsafe.Add(a, uint32(N)))
	kP = AQ
	goto aP
fZ:
	p = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_ge(p, float64(0)) == 0 {
		goto gi
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		kP = p
		goto aP
	}
gi:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aQ
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aQ
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
gj:
	bm = base.I64_extend_i32_u(ci) | -2212217395085312
	goto aE
f0:
	ht = 9221120237041090560
	goto f1
aQ:
	o6 = 0
	cg = Fn3674(m, o6, 4)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, _consts[26]))
	aj = cg + o7
	hu = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = hu
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(p, float64(0))
	if uint64(hu) < 4294967296 {
		goto gk
	}
	ch = 2
gl:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ch
	ci = cg
	goto gj
gk:
	ch = 1
	goto gl
aR:
	bn = hv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kQ)) | -2251799813685248
	goto aG
aF:
	AR = *(*float64)(unsafe.Add(a, uint32(O)))
	kQ = AR
	goto aR
f2:
	q = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_ge(q, float64(0)) == 0 {
		goto gm
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		kQ = q
		goto aR
	}
gm:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aS
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aS
	}
	cl = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
gn:
	bn = base.I64_extend_i32_u(cl) | -2212217395085312
	goto aG
f3:
	hy = 9221120237041090560
	goto f4
aS:
	o8 = 0
	cj = Fn3674(m, o8, 4)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, _consts[26]))
	ak = cj + o9
	hz = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.F64_lt(q, float64(0))
	if uint64(hz) < 4294967296 {
		goto gp
	}
	ck = 2
gq:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ck
	cl = cj
	goto gn
gp:
	ck = 1
	goto gq
aT:
	bo = hA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kR)) | -2251799813685248
	goto aI
aH:
	AS = *(*float64)(unsafe.Add(a, uint32(P)))
	kR = AS
	goto aT
f5:
	r = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_ge(r, float64(0)) == 0 {
		goto gr
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		kR = r
		goto aT
	}
gr:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto aU
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto aU
	}
	co = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
gs:
	bo = base.I64_extend_i32_u(co) | -2212217395085312
	goto aI
f6:
	hD = 9221120237041090560
	goto f7
aU:
	pa = 0
	cm = Fn3674(m, pa, 4)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, _consts[26]))
	al = cm + pb
	hE = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(r, float64(0))
	if uint64(hE) < 4294967296 {
		goto gt
	}
	cn = 2
gu:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cn
	co = cm
	goto gs
gt:
	cn = 1
	goto gu
aV:
	bp = hF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kS)) | -2251799813685248
	goto aK
aJ:
	AT = *(*float64)(unsafe.Add(a, uint32(Q)))
	kS = AT
	goto aV
f8:
	s = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_ge(s, float64(0)) == 0 {
		goto gv
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		kS = s
		goto aV
	}
gv:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto aW
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto aW
	}
	cr = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
gw:
	bp = base.I64_extend_i32_u(cr) | -2212217395085312
	goto aK
f9:
	hI = 9221120237041090560
	goto ga
aW:
	pc = 0
	cp = Fn3674(m, pc, 4)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, _consts[26]))
	am = cp + pd
	hJ = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = hJ
	*(*int32)(unsafe.Add(a, uint32(am))) = base.F64_lt(s, float64(0))
	if uint64(hJ) < 4294967296 {
		goto gx
	}
	cq = 2
gy:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cq
	cr = cp
	goto gw
gx:
	cq = 1
	goto gy
aX:
	bq = hK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kT)) | -2251799813685248
	goto aM
aL:
	AU = *(*float64)(unsafe.Add(a, uint32(R)))
	kT = AU
	goto aX
gb:
	t = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_ge(t, float64(0)) == 0 {
		goto gz
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		kT = t
		goto aX
	}
gz:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto aY
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto aY
	}
	cu = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
gA:
	bq = base.I64_extend_i32_u(cu) | -2212217395085312
	goto aM
gc:
	hN = 9221120237041090560
	goto gd
aY:
	pe = 0
	cs = Fn3674(m, pe, 4)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, _consts[26]))
	an = cs + pf
	hO = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = hO
	*(*int32)(unsafe.Add(a, uint32(an))) = base.F64_lt(t, float64(0))
	if uint64(hO) < 4294967296 {
		goto gB
	}
	ct = 2
gC:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ct
	cu = cs
	goto gA
gB:
	ct = 1
	goto gC
ey:
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cv = pi
	goto ez
eA:
	hP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = hP
	hQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = hQ
	yi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = yj
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hP
	pj = Fn3787(m, b+2496, b+2480)
	a = m.M
	if pj == 0 {
		goto d
	}
	goto e
eo:
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cw = pl
	goto ep
ew:
	h7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = h7
	h8 = 4683105345965391872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = h8
	yA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = yB
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h7
	pu = Fn3787(m, b+2560, b+2544)
	a = m.M
	if pu != 0 {
		goto e
	}
	h9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = h9
	ia = 4683104246453764096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = ia
	yC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = yD
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h9
	pv = Fn3787(m, b+2528, b+2512)
	a = m.M
	if pv == 0 {
		goto d
	}
	goto e
ev:
	h1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = h1
	h2 = 4683093801093300224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = h2
	yu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = yv
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = h1
	pr = Fn3787(m, b+2816, b+2800)
	a = m.M
	if pr != 0 {
		goto e
	}
	h3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = h3
	h4 = 4683095450360741888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = h4
	yw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = yx
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h3
	ps = Fn3787(m, b+2784, b+2768)
	a = m.M
	if ps != 0 {
		goto e
	}
	h5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = h5
	h6 = 4683096549872369664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = h6
	yy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = yz
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h5
	pt = Fn3787(m, b+2752, b+2736)
	a = m.M
	if pt == 0 {
		goto d
	}
	goto e
eu:
	hZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = hZ
	h0 = 4683083355732836352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = h0
	ys = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = yt
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hZ
	pq = Fn3787(m, b+2720, b+2704)
	a = m.M
	if pq == 0 {
		goto d
	}
	goto e
es:
	hX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = hX
	hY = 4683036626488655872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = hY
	yq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = yr
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hX
	pp = Fn3787(m, b+2688, b+2672)
	a = m.M
	if pp == 0 {
		goto d
	}
	goto e
er:
	hV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = hV
	hW = 4683025081616564224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = hW
	yo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = yp
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hV
	po = Fn3787(m, b+2656, b+2640)
	a = m.M
	if po == 0 {
		goto d
	}
	goto e
eq:
	hT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = hT
	hU = 4683008039186333696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = hU
	ym = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = yn
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hT
	pn = Fn3787(m, b+2624, b+2608)
	a = m.M
	if pn == 0 {
		goto d
	}
	goto e
et:
	hR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = hR
	hS = 4683081156709580800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = hS
	yk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = yl
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hR
	pm = Fn3787(m, b+2592, b+2576)
	a = m.M
	if pm == 0 {
		goto d
	}
	goto e
eh:
	px = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cx = px
	goto ei
el:
	ii = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = ii
	ij = 4683059166477025280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = ij
	yK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = yL
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ii
	pB = Fn3787(m, b+2944, b+2928)
	a = m.M
	if pB == 0 {
		goto d
	}
	goto e
ek:
	ig = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = ig
	ih = 4683034977221214208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = ih
	yI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = yJ
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ig
	pA = Fn3787(m, b+2912, b+2896)
	a = m.M
	if pA == 0 {
		goto d
	}
	goto e
ej:
	id = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = id
	ie = 4683001991872380928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = ie
	yG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = yH
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = id
	pz = Fn3787(m, b+2880, b+2864)
	a = m.M
	if pz == 0 {
		goto d
	}
	goto e
em:
	ib = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = ib
	ic = 4683082256221208576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = ic
	yE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = yF
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ib
	py = Fn3787(m, b+2848, b+2832)
	a = m.M
	if py == 0 {
		goto d
	}
	goto e
ee:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cy = pD
	goto ef
d9:
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cz = pG
	goto ea
ec:
	io = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = io
	ip = 4683050370384003072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = ip
	yQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = yR
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = io
	pI = Fn3787(m, b+3040, b+3024)
	a = m.M
	if pI == 0 {
		goto d
	}
	goto e
eb:
	im = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = im
	in = 4683028380151447552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = in
	yO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = yP
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = im
	pH = Fn3787(m, b+3008, b+2992)
	a = m.M
	if pH == 0 {
		goto d
	}
	goto e
d6:
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cA = pK
	goto d7
d3:
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cB = pN
	goto d4
dY:
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cC = pQ
	goto dZ
d1:
	iw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = iw
	ix = 4683102047430508544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = ix
	yY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iw
	pS = Fn3787(m, b+3168, b+3152)
	a = m.M
	if pS == 0 {
		goto d
	}
	goto e
d0:
	iu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = iu
	iv = 4681728757407416320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = iv
	yW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = yX
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iu
	pR = Fn3787(m, b+3136, b+3120)
	a = m.M
	if pR == 0 {
		goto d
	}
	goto e
dT:
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cD = pU
	goto dU
dW:
	iA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = iA
	iB = 4683085554756091904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = iB
	y2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = y3
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iA
	pW = Fn3787(m, b+3232, b+3216)
	a = m.M
	if pW == 0 {
		goto d
	}
	goto e
dV:
	iy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = iy
	iz = 4683073460128186368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = iz
	y0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = y1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = iy
	pV = Fn3787(m, b+3200, b+3184)
	a = m.M
	if pV == 0 {
		goto d
	}
	goto e
dQ:
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cE = pY
	goto dR
dN:
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cF = p1
	goto dO
dK:
	p4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cG = p4
	goto dL
do:
	kU = float64(166648)
	goto dp
aZ:
	bu = iO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kV)) | -2251799813685248
	goto aq
ap:
	AV = *(*float64)(unsafe.Add(a, uint32(S)))
	kV = AV
	goto aZ
dq:
	u = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_ge(u, float64(0)) == 0 {
		goto gD
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		kV = u
		goto aZ
	}
gD:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto a0
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto a0
	}
	cJ = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
gE:
	bu = base.I64_extend_i32_u(cJ) | -2212217395085312
	goto aq
dr:
	iR = 9221120237041090560
	goto ds
a0:
	qa = 0
	cH = Fn3674(m, qa, 4)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = cH + qb
	iS = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = iS
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(u, float64(0))
	if uint64(iS) < 4294967296 {
		goto gF
	}
	cI = 2
gG:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cI
	cJ = cH
	goto gE
gF:
	cI = 1
	goto gG
a1:
	bv = iT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kW)) | -2251799813685248
	goto as
ar:
	AW = *(*float64)(unsafe.Add(a, uint32(T)))
	kW = AW
	goto a1
dt:
	v = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_ge(v, float64(0)) == 0 {
		goto gH
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		kW = v
		goto a1
	}
gH:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto a2
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto a2
	}
	cM = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
gI:
	bv = base.I64_extend_i32_u(cM) | -2212217395085312
	goto as
du:
	iW = 9221120237041090560
	goto dv
a2:
	qc = 0
	cK = Fn3674(m, qc, 4)
	a = m.M
	qd = *(*int32)(unsafe.Add(a, _consts[26]))
	ap = cK + qd
	iX = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(v, float64(0))
	if uint64(iX) < 4294967296 {
		goto gJ
	}
	cL = 2
gK:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cL
	cM = cK
	goto gI
gJ:
	cL = 1
	goto gK
a3:
	bw = iY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kX)) | -2251799813685248
	goto au
at:
	AX = *(*float64)(unsafe.Add(a, uint32(U)))
	kX = AX
	goto a3
dw:
	w = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_ge(w, float64(0)) == 0 {
		goto gL
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		kX = w
		goto a3
	}
gL:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto a4
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto a4
	}
	cP = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
gM:
	bw = base.I64_extend_i32_u(cP) | -2212217395085312
	goto au
dx:
	i1 = 9221120237041090560
	goto dy
a4:
	qe = 0
	cN = Fn3674(m, qe, 4)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, _consts[26]))
	aq = cN + qf
	i2 = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = i2
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(w, float64(0))
	if uint64(i2) < 4294967296 {
		goto gN
	}
	cO = 2
gO:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cO
	cP = cN
	goto gM
gN:
	cO = 1
	goto gO
a5:
	bx = i3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kY)) | -2251799813685248
	goto aw
av:
	AY = *(*float64)(unsafe.Add(a, uint32(V)))
	kY = AY
	goto a5
dz:
	x = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_ge(x, float64(0)) == 0 {
		goto gP
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		kY = x
		goto a5
	}
gP:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto a6
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto a6
	}
	cS = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
gQ:
	bx = base.I64_extend_i32_u(cS) | -2212217395085312
	goto aw
dA:
	i6 = 9221120237041090560
	goto dB
a6:
	qg = 0
	cQ = Fn3674(m, qg, 4)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, _consts[26]))
	ar = cQ + qh
	i7 = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = i7
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(x, float64(0))
	if uint64(i7) < 4294967296 {
		goto gR
	}
	cR = 2
gS:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cR
	cS = cQ
	goto gQ
gR:
	cR = 1
	goto gS
a7:
	by = i8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kZ)) | -2251799813685248
	goto ay
ax:
	AZ = *(*float64)(unsafe.Add(a, uint32(W)))
	kZ = AZ
	goto a7
dC:
	y = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.F64_ge(y, float64(0)) == 0 {
		goto gT
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		kZ = y
		goto a7
	}
gT:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto a8
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto a8
	}
	cV = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
gU:
	by = base.I64_extend_i32_u(cV) | -2212217395085312
	goto ay
dD:
	jb = 9221120237041090560
	goto dE
a8:
	qi = 0
	cT = Fn3674(m, qi, 4)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, _consts[26]))
	as = cT + qj
	jc = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = jc
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(y, float64(0))
	if uint64(jc) < 4294967296 {
		goto gV
	}
	cU = 2
gW:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cU
	cV = cT
	goto gU
gV:
	cU = 1
	goto gW
a9:
	bz = jd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k0)) | -2251799813685248
	goto aA
az:
	A0 = *(*float64)(unsafe.Add(a, uint32(X)))
	k0 = A0
	goto a9
dF:
	z = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_ge(z, float64(0)) == 0 {
		goto gX
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		k0 = z
		goto a9
	}
gX:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto ba
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto ba
	}
	cY = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
gY:
	bz = base.I64_extend_i32_u(cY) | -2212217395085312
	goto aA
dG:
	jg = 9221120237041090560
	goto dH
ba:
	qk = 0
	cW = Fn3674(m, qk, 4)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, _consts[26]))
	at = cW + ql
	jh = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = jh
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(z, float64(0))
	if uint64(jh) < 4294967296 {
		goto gZ
	}
	cX = 2
g0:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cX
	cY = cW
	goto gY
gZ:
	cX = 1
	goto g0
bb:
	bC = jo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k1)) | -2251799813685248
	goto aa
Z:
	A2 = *(*float64)(unsafe.Add(a, uint32(Y)))
	k1 = A2
	goto bb
c0:
	A = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_ge(A, float64(0)) == 0 {
		goto g1
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		k1 = A
		goto bb
	}
g1:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto bc
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto bc
	}
	c1 = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
g2:
	bC = base.I64_extend_i32_u(c1) | -2212217395085312
	goto aa
c1:
	jr = 9221120237041090560
	goto c2
bc:
	qq = 0
	cZ = Fn3674(m, qq, 4)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, _consts[26]))
	au = cZ + qr
	js = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = js
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(A, float64(0))
	if uint64(js) < 4294967296 {
		goto g3
	}
	c0 = 2
g4:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = c0
	c1 = cZ
	goto g2
g3:
	c0 = 1
	goto g4
bd:
	bD = jt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k2)) | -2251799813685248
	goto ac
ab:
	A3 = *(*float64)(unsafe.Add(a, uint32(Z)))
	k2 = A3
	goto bd
c3:
	B = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_ge(B, float64(0)) == 0 {
		goto g5
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		k2 = B
		goto bd
	}
g5:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto be
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto be
	}
	c4 = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
g6:
	bD = base.I64_extend_i32_u(c4) | -2212217395085312
	goto ac
c4:
	jw = 9221120237041090560
	goto c5
be:
	qs = 0
	c2 = Fn3674(m, qs, 4)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, _consts[26]))
	av = c2 + qt
	jx = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = jx
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(B, float64(0))
	if uint64(jx) < 4294967296 {
		goto g7
	}
	c3 = 2
g8:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = c3
	c4 = c2
	goto g6
g7:
	c3 = 1
	goto g8
bf:
	bE = jy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k3)) | -2251799813685248
	goto ae
ad:
	A4 = *(*float64)(unsafe.Add(a, uint32(aa)))
	k3 = A4
	goto bf
c6:
	C = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_ge(C, float64(0)) == 0 {
		goto g9
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		k3 = C
		goto bf
	}
g9:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto bg
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto bg
	}
	c7 = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
ha:
	bE = base.I64_extend_i32_u(c7) | -2212217395085312
	goto ae
c7:
	jB = 9221120237041090560
	goto c8
bg:
	qu = 0
	c5 = Fn3674(m, qu, 4)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = c5 + qv
	jC = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = jC
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(C, float64(0))
	if uint64(jC) < 4294967296 {
		goto hb
	}
	c6 = 2
hc:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = c6
	c7 = c5
	goto ha
hb:
	c6 = 1
	goto hc
bh:
	bF = jD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k4)) | -2251799813685248
	goto ag
af:
	A5 = *(*float64)(unsafe.Add(a, uint32(ab)))
	k4 = A5
	goto bh
c9:
	D = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_ge(D, float64(0)) == 0 {
		goto hd
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		k4 = D
		goto bh
	}
hd:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto bi
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto bi
	}
	da = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
he:
	bF = base.I64_extend_i32_u(da) | -2212217395085312
	goto ag
da:
	jG = 9221120237041090560
	goto db
bi:
	qw = 0
	c8 = Fn3674(m, qw, 4)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, _consts[26]))
	ax = c8 + qx
	jH = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = jH
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(D, float64(0))
	if uint64(jH) < 4294967296 {
		goto hf
	}
	c9 = 2
hg:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = c9
	da = c8
	goto he
hf:
	c9 = 1
	goto hg
bj:
	bG = jI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k5)) | -2251799813685248
	goto ai
ah:
	A6 = *(*float64)(unsafe.Add(a, uint32(ac)))
	k5 = A6
	goto bj
dc:
	E = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_ge(E, float64(0)) == 0 {
		goto hh
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		k5 = E
		goto bj
	}
hh:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto bk
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto bk
	}
	dd = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
hi:
	bG = base.I64_extend_i32_u(dd) | -2212217395085312
	goto ai
dd:
	jL = 9221120237041090560
	goto de
bk:
	qy = 0
	db = Fn3674(m, qy, 4)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, _consts[26]))
	ay = db + qz
	jM = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = jM
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(E, float64(0))
	if uint64(jM) < 4294967296 {
		goto hj
	}
	dc = 2
hk:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = dc
	dd = db
	goto hi
hj:
	dc = 1
	goto hk
bl:
	bH = jN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k6)) | -2251799813685248
	goto ak
aj:
	A7 = *(*float64)(unsafe.Add(a, uint32(ad)))
	k6 = A7
	goto bl
df:
	F = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_ge(F, float64(0)) == 0 {
		goto hl
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		k6 = F
		goto bl
	}
hl:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto bm
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto bm
	}
	dg = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
hm:
	bH = base.I64_extend_i32_u(dg) | -2212217395085312
	goto ak
dg:
	jQ = 9221120237041090560
	goto dh
bm:
	qA = 0
	de = Fn3674(m, qA, 4)
	a = m.M
	qB = *(*int32)(unsafe.Add(a, _consts[26]))
	az = de + qB
	jR = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(F, float64(0))
	if uint64(jR) < 4294967296 {
		goto hn
	}
	df = 2
ho:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = df
	dg = de
	goto hm
hn:
	df = 1
	goto ho
bn:
	bI = jS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k7)) | -2251799813685248
	goto am
al:
	A8 = *(*float64)(unsafe.Add(a, uint32(ae)))
	k7 = A8
	goto bn
di:
	G = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_ge(G, float64(0)) == 0 {
		goto hp
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		k7 = G
		goto bn
	}
hp:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto bo
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto bo
	}
	dj = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
hq:
	bI = base.I64_extend_i32_u(dj) | -2212217395085312
	goto am
dj:
	jV = 9221120237041090560
	goto dk
bo:
	qC = 0
	dh = Fn3674(m, qC, 4)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, _consts[26]))
	aA = dh + qD
	jW = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = jW
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(G, float64(0))
	if uint64(jW) < 4294967296 {
		goto hr
	}
	di = 2
hs:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = di
	dj = dh
	goto hq
hr:
	di = 1
	goto hs
bp:
	bJ = jX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k8)) | -2251799813685248
	goto ao
an:
	A9 = *(*float64)(unsafe.Add(a, uint32(af)))
	k8 = A9
	goto bp
dl:
	H = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_ge(H, float64(0)) == 0 {
		goto ht
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		k8 = H
		goto bp
	}
ht:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto bq
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto bq
	}
	dm = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
hu:
	bJ = base.I64_extend_i32_u(dm) | -2212217395085312
	goto ao
dm:
	j0 = 9221120237041090560
	goto dn
bq:
	qE = 0
	dk = Fn3674(m, qE, 4)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = dk + qF
	j1 = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = j1
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(H, float64(0))
	if uint64(j1) < 4294967296 {
		goto hv
	}
	dl = 2
hw:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dl
	dm = dk
	goto hu
hv:
	dl = 1
	goto hw
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, cu, b, bq, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, br, cv, bs, cw, cx, cy, cz, bt, bu, bv, bw, bx, by int32
	var bz, j, k, l, n, o, p, q, r, s, f, t, u, v, w, g int32
	var c, x, h, y, d, e, i, a2, A, C, L, N, O, P, ab, af int32
	var ag, bA, bB, aj, ak, cA, cB, cC, cD, bC, cE, bD, a3, al, bE, cF int32
	var cG, cH, a4, bF, au, bG, a5, a6, cI, cJ, cK, cL, cM, U, V, W int32
	var X, aa, ad, as, ac, cN, cO, cP, cQ, cR, cS, D, E, F, G, H int32
	var ah, ai, bH, Q, R, cT, cU, bI, cV, bJ, cW, a7, ap, am, cX, cY int32
	var cZ, c0, bK, c1, c2, c3, c4, c5, a8, c6, c7, an, a9, c8, c9, da int32
	var bL, bM, db, dc, bN, ba, bb, at, bO, dd, de, bP, df, bQ, dg, bR int32
	var bS, dh, di, dj, dk, bc, Y, bT, dl, dm, dn, bU, bV, do, dp, dq int32
	var bW, dr, ds, dt, bX, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, bY int32
	var bZ, bd, b0, b1, dE, be, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea int32
	var bf, bg, bh, bi, z, S, T, bj, aq, b2, bk, b3, eb, ec, ed, b4 float64
	var b5, K, Z, ee, bl, ef, I, J, ar, b6, bm, b7, eg, b8, b9, eh float64
	var ca, ei, cb, ej, ek, el, em, en, eo float64
	var ae, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, cc, cd, eJ, eK, eL, eM, ce, eN, av, eO, eP int64
	var cf, cg, aw, eQ, eR, eS, eT, ch, eU, eV, eW, eX, eY, bn, eZ, e0 int64
	var e1, e2, e3, e4, e5, ci, cj, e6, e7, e8, e9, fa, fb, fc, ao, ck int64
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, cl, cm, fB, fC, cn, co, fD, fE int64
	var fF, fG, fH, fI, cp, cq, fJ, fK, fL, fM, fN, fO, cr, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, cs, fX, fY, fZ, f0, f1, f2, bo, bp, f3, f4 int64
	var ct, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	_, _, _, _, _, _ = cL, da, dc, dd, dh, dj
	B = 0
	bf = float64(0)
	cu = m.G0
	b = cu - 3504
	m.G0 = b
	bq = -1
	ax = B
	ay = B
	bg = bf
	bh = bf
	az = B
	aA = B
	aB = B
	aC = B
	aD = B
	aE = B
	aF = B
	aG = B
	aH = B
	aI = B
	aJ = B
	aK = B
	aL = B
	aM = B
	aN = B
	aO = B
	aP = B
	aQ = B
	aR = B
	bi = bf
	aS = B
	aT = B
	aU = B
	aV = B
	aW = B
	aX = B
	aY = B
	aZ = B
	a0 = B
	a1 = B
	br = B
w:
	if bq == 1 {
		goto x
	}
	if 33030144 <= uint32(b+1280) {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(cv-(b+1280)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = aL
	bs = 1
	cw = aM & bs
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(cw)
	cx = aN & bs
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = a1
	Fn1427(m, b+1280)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
l:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ae
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eq
	cz = 0
	bt = *(*int32)(unsafe.Add(a, _consts[26]))
	bu = bt + l1
	bv = l2 + 8
	bw = b + 1192
	bx = b + 1240
	by = b + 1272
	bz = cz
	j = bw
	k = bv
	l = by
	n = bv
	o = b + 936
	p = bx
	q = b + 728
	r = b + 776
	s = bw
	f = b + 840
	t = bu + 2592
	u = bu + 2584
	z = base.F64_convert_i32_u(l1)
	v = b + 1048
	w = b + 1176
	g = b + 1064
	c = b + 1224
	x = b + 3344
	h = bt
	y = b + 1080
	d = b + 1256
	e = bx
	i = by
y:
	a2 = bz
	A = ax
	C = ay
	S = bg
	T = bh
	L = az
	N = aA
	O = aB
	P = aC
	ab = aD
	af = aM
	ag = aN
	bA = br
m:
	switch a2 {
	case 0:
		goto z
	default:
	}
	if bA != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = z
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int64)(unsafe.Add(a, uint32(s))) = eN
	ed = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	bG = 1
	a5 = af & bG
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = av
	a6 = ag & bG
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
	Fn2475(m, b+960, b+696, b+680)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cg
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eT
	Fn2469(m, b+928, b+664, b+648, b+632, b+616)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(o)))
	if 1 < uint64(ch+-1) {
		goto B
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto g
	}
C:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[662]))
	*(*int32)(unsafe.Add(a, _consts[662])) = cM + -1
	K = base.F64_add(S, float64(1))
	Z = T
	U = L
	V = N
	W = O
	X = P
	aa = ab
	ad = af
	as = ag
D:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = K
	ac = as & 1
	if ac == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	bl = base.F64_convert_i32_u(cN)
	bn = 1
F:
	*(*float64)(unsafe.Add(a, uint32(b)+3336)) = bl
	*(*int64)(unsafe.Add(a, uint32(x))) = bn
	eZ = *(*int64)(unsafe.Add(a, uint32(p)))
	if eZ != 1 {
		goto n
	}
	if bn != 1 {
		goto n
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_lt(ef, bl) != 0 {
		goto o
	}
	I = K
	J = Z
	D = U
	E = V
	F = W
	G = X
	H = aa
	ah = ad
	ai = as
b:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	bH = 1
	Q = ah & bH
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	R = ai & bH
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e5
	Fn3806(m, b+896, b+536, 146088, 1667528)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e7
	Fn3806(m, b+880, b+520, 148856, 1667600)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(e)))
	if fa == 1 {
		bJ = b + 1232
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	bI = b + 864
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fc
	Fn1523(m, bI, b+504)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bJ = bI
G:
	ar = *(*float64)(unsafe.Add(a, uint32(bJ)))
	if base.F64_lt(base.F64_abs(ar), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	Y = C
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
I:
	if bT&16384 == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	switch dl {
	case 0:
		goto J
	default:
	case 7:
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fG
	Fn1559(m, b+848, b+488, 5712, b+472, 1667672, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fI
M:
	a2 = 0
	C = Y
	S = I
	T = J
	L = D
	N = E
	O = F
	P = G
	ab = H
	af = ah
	ag = ai
	goto m
d:
	m.G0 = b + 3504
	return
q:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
h:
	goto N
a:
	dD = int32(m.ExcTag)
	gi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dD == 0 {
		goto O
	}
	m.ExcPending = 1
P:
	return
x:
	bz = 1
	j = aE
	k = aF
	l = aG
	n = aH
	o = aI
	p = aJ
	q = aK
	r = aL
	s = aO
	f = aP
	t = aQ
	u = aR
	z = bi
	v = aS
	w = aT
	g = aU
	c = aV
	x = aW
	h = aX
	y = aY
	d = aZ
	e = a0
	i = a1
	goto y
H:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	if 9218868437227405311 < base.I64_reinterpret_f64(ar)&9223372036854775807 {
		bc = 0
		goto Q
	}
	b6 = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(ar, base.F64_mul(base.F64_trunc(base.F64_mul(ar, float64(2.3283064365386963e-10))), b6)), ar)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto R
	}
	b7 = bm
S:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b7))
Q:
	Y = bc
	bT = bc
	goto I
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[662]))
	*(*int32)(unsafe.Add(a, _consts[662])) = dk + -1
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[662]))
	*(*int32)(unsafe.Add(a, _consts[662])) = di + -1
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = K
	if ac == 0 {
		goto T
	}
	if base.F64_gt(K, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto r
	}
	ap = A
	am = base.I32_trunc_sat_f64_u(K)
U:
	if 2147483646 < uint32(am) {
		goto s
	}
	if base.F64_ne(K, base.F64_convert_i32_u(am)) != 0 {
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cX) <= uint32(am) {
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cY) <= uint32(am) {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	ao = *(*int64)(unsafe.Add(a, uint32(h+cZ+am<<3)))
	if ao != 0 {
		goto V
	}
t:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
i:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fe
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c1 != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	c2 = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fg
	Fn2157(m, b+1168, b+40, am)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
W:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fi
	an = ap
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	a9 = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fA
	Fn3806(m, b+992, b+24, 189040, 1667384)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fC
	Fn3806(m, b+976, b+8, 3152, 1667456)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = 0
	bL = *(*int32)(unsafe.Add(a, _consts[662]))
	bM = bL + 1
	*(*int32)(unsafe.Add(a, _consts[662])) = bM
	cn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cn
	db = *(*int32)(unsafe.Add(a, _consts[663]))
	if bL < db {
		bQ = bM
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	dc = 0
	bN = *(*int32)(unsafe.Add(a, _consts[662]))
	ba = *(*int32)(unsafe.Add(a, _consts[663]))
	if bN <= ba {
		bO = ba
		goto X
	}
	bb = ba
Y:
	if bb != 0 {
		goto Z
	}
	at = 8
aa:
	if at < bN {
		bb = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[663])) = at
	bO = at
X:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[664]))
	bP = Fn1423(m, de, bO*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[664])) = bP
	if bP != 0 {
		goto ab
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	bB = 1
	aj = af & bB
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(aj)
	ak = ag & bB
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	er = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = es
	Fn3806(m, b+1232, b+232, 86328, 1667096)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(d)))
	if ev != 1 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = ab
		ah = af
		ai = ag
		goto b
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_ne(bj, float64(0))&base.F64_ne(bj, float64(11))&base.F64_ne(bj, float64(15)) != 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = ab
		ah = af
		ai = ag
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if cB != 9 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ex
	Fn1996(m, b+1136, b+200)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ez
ad:
	eE = *(*int64)(unsafe.Add(a, uint32(e)))
	if eE == 1 {
		bD = b + 1232
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	bC = b + 1104
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eG
	Fn1523(m, bC, b+184)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bD = bC
ae:
	aq = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_lt(base.F64_abs(aq), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	al = ab
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
ag:
	if bE&16384 == 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = al
		ah = af
		ai = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eI
	Fn3806(m, b+1088, b+168, 147224, 1667240)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cd
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if cG != 7 {
		goto ah
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(eb) == 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = al
		ah = af
		ai = ag
		goto b
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eK
	Fn3806(m, b+1216, b+152, 187728, 1667312)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eM
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a4 = base.I32_trunc_sat_f64_u(ec)
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	if ce != 7 {
		goto ai
	}
	if a4 == 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = al
		ah = af
		ai = ag
		goto b
	}
ai:
	bF = base.I32_wrap_i64(ce)
	au = h + a4
	K = float64(0)
	Z = base.F64_convert_i32_u(a4)
	U = au + 4
	V = au + 8
	W = au
	X = au
	aa = al
	ad = base.B2i32(bF&-129 == 67)
	as = base.B2i32(bF == 72)
	goto D
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eB
	Fn3806(m, b+1120, b+216, 48512, 1667168)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eD
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	if 9218868437227405311 < base.I64_reinterpret_f64(aq)&9223372036854775807 {
		a3 = 0
		goto aj
	}
	b2 = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), b2)), aq)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto ak
	}
	b3 = bk
al:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b3))
aj:
	al = a3
	bE = a3
	goto ag
ak:
	b3 = base.F64_add(bk, b2)
	goto al
B:
	if ch == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	eU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eV
	cK = Fn3680(m, b+600)
	a = m.M
	if cK == 0 {
		goto g
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	cO = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eX
	Fn2465(m, b+1072, b+584)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(y)))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bl = ee
	bn = eY
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	cQ = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(cQ)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e3
	cR = Fn3800(m, b+568, b+552)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == -1 {
		goto o
	}
	I = K
	J = Z
	D = U
	E = V
	F = W
	G = X
	H = aa
	ah = ad
	ai = as
	goto b
T:
	a8 = ad & 1
	if a8 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fq
	Fn1679(m, b+1024, b+104, b+88)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fs
	an = A
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	cW = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	if base.F64_gt(K, float64(0)) != 0 {
		goto an
	}
	a7 = 0
ao:
	ap = a7
	am = a7
	goto U
an:
	a7 = -1
	goto ao
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	c4 = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	Fn2471(m, b+1184, b+72, b+56)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	an = ap
	goto j
V:
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(g))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ao
		goto i
	}
	if ao&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3356)) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
		*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
		*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
		*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
		*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
		*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
		c0 = ad & 1
		*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(c0)
		*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
		*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
		*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
		bK = b + 1056
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = int64(uint64(ao)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fw
	Fn2471(m, b+1008, b+136, b+120)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fy
	an = A
	goto j
u:
	dg = *(*int32)(unsafe.Add(a, _consts[664]))
	bR = dg + bQ*164 + -164
	bS = b + 716
	if bS == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	a2 = 1
	A = an
	S = K
	T = Z
	L = U
	N = V
	O = W
	P = X
	ab = aa
	af = ad
	ag = as
	bA = 0
	goto m
ab:
	df = *(*int32)(unsafe.Add(a, _consts[662]))
	bQ = df
	goto u
Z:
	at = bb << 1
	goto aa
ap:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b7 = base.F64_add(bm, b6)
	goto S
p:
	cp = *(*int64)(unsafe.Add(a, uint32(n)))
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	cq = *(*int64)(unsafe.Add(a, uint32(l)))
	if cq != 1 {
		goto aq
	}
	if cp != 1 {
		goto e
	}
	if base.F64_eq(b9, b8) != 0 {
		goto h
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fO
	Fn3806(m, b+832, b+424, 149136, 1667744)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if dq != 7 {
		goto f
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(eh) != 0 {
		goto f
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(k)))
	bW = base.I32_wrap_i64(cr)
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fQ
	Fn3806(m, b+816, b+408, 5712, 1667816)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fS
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds != 7 {
		goto as
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(ei) == 0 {
		goto k
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fU
	Fn3806(m, b+800, b+392, 5712, 1667888)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fW
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	cs = *(*int64)(unsafe.Add(a, uint32(j)))
	if cs != 1 {
		goto at
	}
	if cr != 1 {
		goto c
	}
	if base.F64_ne(cb, ca) != 0 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
K:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(eg) == 0 {
		goto p
	}
	goto L
J:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	Fn3694(m, 42, 85048)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto q
aq:
	bU = base.I32_wrap_i64(cp)
	bV = base.I32_wrap_i64(cq)
	if bV&-129 != 67 {
		goto au
	}
	if bU&-129 == 67 {
		goto av
	}
au:
	if bV != bU {
		goto e
	}
	if base.I32_trunc_sat_f64_u(b9) != base.I32_trunc_sat_f64_u(b8) {
		goto e
	}
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fM
	do = Fn3787(m, b+456, b+440)
	a = m.M
	if do != 0 {
		goto h
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f4
	Fn3806(m, b+768, b+312, 149136, 1668032)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ct = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f6
	Fn3806(m, b+752, b+296, 5712, 1668104)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f8
	if base.I32_wrap_i64(ct) != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	Fn3694(m, 42, 85048)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f2
	Fn3806(m, b+784, b+344, 5712, 1667960)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	Fn3806(m, b+832, b+328, 149136, 1667744)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if dx != 7 {
		goto f
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(ej) == 0 {
		goto ar
	}
	goto f
at:
	bX = base.I32_wrap_i64(cs)
	if bX&-129 != 67 {
		goto ax
	}
	if bW&-129 == 67 {
		goto ay
	}
ax:
	if bX != bW {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cb) == base.I32_trunc_sat_f64_u(ca) {
		goto k
	}
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f0
	du = Fn3787(m, b+376, b+360)
	a = m.M
	if du == 0 {
		goto c
	}
	goto k
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gc
	Fn1559(m, b+736, b+280, 5712, b+264, 1668176, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3368)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3380)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3395)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+3412)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3436)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3468)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3492)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = i
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gg
	Fn3806(m, b+720, b+248, 149136, 1668248)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+720))
	gh = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i))) = gh
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = el
	goto M
O:
	bY = int32(gi)
	m.G0 = b
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = b + 716
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if b1 == 0 {
		goto v
	}
	if b0 == 0 {
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dE == b0 {
		goto az
	}
	be = 0
aA:
	if be != 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(b)+3500))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+3496))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+3492))
		dI = *(*int32)(unsafe.Add(a, uint32(b)+3488))
		dJ = *(*int32)(unsafe.Add(a, uint32(b)+3484))
		dK = *(*int32)(unsafe.Add(a, uint32(b)+3480))
		dL = *(*int32)(unsafe.Add(a, uint32(b)+3476))
		dM = *(*int32)(unsafe.Add(a, uint32(b)+3472))
		dN = *(*int32)(unsafe.Add(a, uint32(b)+3468))
		dO = *(*int32)(unsafe.Add(a, uint32(b)+3464))
		em = *(*float64)(unsafe.Add(a, uint32(b)+3456))
		dP = *(*int32)(unsafe.Add(a, uint32(b)+3452))
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+3448))
		dR = *(*int32)(unsafe.Add(a, uint32(b)+3444))
		dS = *(*int32)(unsafe.Add(a, uint32(b)+3440))
		dT = *(*int32)(unsafe.Add(a, uint32(b)+3436))
		dU = *(*int32)(unsafe.Add(a, uint32(b)+3432))
		dV = *(*int32)(unsafe.Add(a, uint32(b)+3428))
		dW = *(*int32)(unsafe.Add(a, uint32(b)+3424))
		dX = *(*int32)(unsafe.Add(a, uint32(b)+3420))
		dY = *(*int32)(unsafe.Add(a, uint32(b)+3416))
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+3412))
		d0 = *(*int32)(unsafe.Add(a, uint32(b)+3408))
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+3404))
		d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3403)))
		d3 = *(*int32)(unsafe.Add(a, uint32(b)+3396))
		d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3395)))
		d5 = *(*int32)(unsafe.Add(a, uint32(b)+3388))
		d6 = *(*int32)(unsafe.Add(a, uint32(b)+3384))
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+3380))
		en = *(*float64)(unsafe.Add(a, uint32(b)+3368))
		eo = *(*float64)(unsafe.Add(a, uint32(b)+3360))
		d8 = *(*int32)(unsafe.Add(a, uint32(b)+3356))
		d9 = *(*int32)(unsafe.Add(a, uint32(b)+3352))
		bq = be
		ax = d8
		ay = d9
		bg = eo
		bh = en
		az = d7
		aA = d6
		aB = d5
		aC = d3
		aD = d1
		aE = d0
		aF = dZ
		aG = dY
		aH = dX
		aI = dW
		aJ = dV
		aK = dU
		aL = dT
		aM = d4
		aN = d2
		aO = dR
		aP = dS
		aQ = dQ
		aR = dP
		bi = em
		aS = dO
		aT = dN
		aU = dM
		aV = dL
		aW = dK
		aX = dJ
		aY = dI
		aZ = dH
		a0 = dG
		a1 = dF
		br = bZ
		goto w
	}
	Fn21(m, bd, bZ)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	be = b1
	goto aA
}
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, p, b, c, W, X, e, F, aZ, f, Y, q, G, a0, Z int32
	var aa, d, ab, ac, ad, H, ae, af, r, h, a1, i, a2, ag, ah, a3 int32
	var ai, a4, aj, ak, a5, al, a6, am, an, a7, ao, a8, I, J, s, t int32
	var ap, a9, ba, aq, ar, K, u, v, as, L, bb, w, j, bc, k, bd int32
	var at, au, be, av, bf, aw, ax, bg, ay, bh, az, aA, bi, aB, bj, N int32
	var aC, x, aD, aE, bk, aF, bl, aG, O, y, P, aH, Q, z, R, A int32
	var S, bm, B, l, bn, n, bo, aI, aJ, bp, aK, bq, aL, aM, br, aN int32
	var bs, aO, aP, bt, aQ, bu, T, aR, C, aS, aT, bv, aU, bw, aV, aW int32
	var aX, U, D, bx, aY, V, E int32
	_ = aZ
	g = l0 + 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l1-l0) < 50 {
		goto i
	}
	W = 0
	X = W - b
	e = b & 3
	F = b & -4
	aZ = base.B2i32(uint32(b) < 4)
	f = g
	Y = W
j:
	if uint32(l1) <= uint32(f) {
		d = f
		goto d
	}
	q = c
	G = f
k:
	a0 = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, q+b*f, q+b*(f+-1), o)
	a = m.M
	if a0 < 0 {
		d = G
		goto d
	}
	Z = 1
	aa = G + Z
	if l1 != aa {
		q = q + b
		G = aa
		goto k
	}
	E = Z
a:
	return E
i:
	if uint32(l1) <= uint32(g) {
		V = g
		goto e
	}
	U = g
	D = c
l:
	bx = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, D+b*g, D+b*l0, o)
	a = m.M
	if bx < 0 {
		V = U
		goto e
	}
	aY = U + 1
	if l1 != aY {
		U = aY
		D = D + b
		goto l
	}
	V = l1
e:
	E = base.B2i32(V == l1)
	goto a
d:
	ab = base.B2i32(l1 == d)
	if l1 == d {
		E = ab
		goto a
	}
	ac = d * b
	ad = c + ac
	H = d + -1
	ae = H * b
	af = c + ae
	if b == 0 {
		goto f
	}
	if uint32(b) < 4 {
		J = 0
		goto m
	}
	r = 0
n:
	h = ad + r
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = af + r
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a1)
	ag = 1
	ah = h + ag
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = i + ag
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(a3)
	aj = 2
	ak = h + aj
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = i + aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a5)
	am = 3
	an = h + am
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = i + am
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(a7)
	I = r + 4
	if F != I {
		r = I
		goto n
	}
	if e == 0 {
		goto f
	}
	J = I
m:
	s = c + (J + ac)
	t = c + (J + ae)
	ap = e
o:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a9)
	aq = 1
	ar = ap + -1
	if ar != 0 {
		s = s + aq
		t = t + aq
		ap = ar
		goto o
	}
f:
	if uint32(d-l0) < 2 {
		goto b
	}
	if uint32(H) <= uint32(l0) {
		goto b
	}
	K = H
	u = af
	v = c + b*(d+-2)
p:
	as = -1
	L = K + as
	bb = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c+K*b, c+L*b, o)
	a = m.M
	if as < bb {
		goto b
	}
	if b == 0 {
		goto g
	}
	if uint32(b) < 4 {
		aC = 0
		goto q
	}
	w = 0
r:
	j = u + w
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = v + w
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bc)
	at = 1
	au = j + at
	be = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = k + at
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(be)
	aw = 2
	ax = j + aw
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = k + aw
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bg)
	az = 3
	aA = j + az
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = k + az
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bi)
	N = w + 4
	if F != N {
		w = N
		goto r
	}
	if e == 0 {
		goto g
	}
	aC = N
q:
	x = aC
	aD = e
s:
	aE = u + x
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aF = v + x
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bk)
	aG = aD + -1
	if aG != 0 {
		x = x + 1
		aD = aG
		goto s
	}
g:
	if uint32(l0) < uint32(L) {
		K = L
		u = u + X
		v = v + X
		goto p
	}
b:
	if uint32(l1-d) < 2 {
		goto c
	}
	O = d + 1
	if uint32(l1) <= uint32(O) {
		goto c
	}
	P = O
	Q = d
	R = ad
	S = c + b*O
	y = P
	aH = Q
	z = R
	A = S
t:
	bm = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c+y*b, c+aH*b, o)
	a = m.M
	if -1 < bm {
		goto c
	}
	if b == 0 {
		goto h
	}
	if uint32(b) < 4 {
		aR = 0
		goto u
	}
	B = 0
v:
	l = A + B
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = z + B
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bn)
	aI = 1
	aJ = l + aI
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = n + aI
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bp)
	aL = 2
	aM = l + aL
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = n + aL
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(br)
	aO = 3
	aP = l + aO
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = n + aO
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(bt)
	T = B + 4
	if F != T {
		B = T
		goto v
	}
	if e == 0 {
		goto h
	}
	aR = T
u:
	C = aR
	aS = e
w:
	aT = A + C
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = z + C
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bv)
	aV = aS + -1
	if aV != 0 {
		C = C + 1
		aS = aV
		goto w
	}
h:
	aW = y + 1
	if aW != l1 {
		P = aW
		Q = y
		R = z + b
		S = A + b
		y = P
		aH = Q
		z = R
		A = S
		goto t
	}
c:
	aX = Y + 1
	if aX != 5 {
		f = d
		Y = aX
		goto j
	}
	E = ab
	goto a
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e4, a, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, a0, fq, fr, s, W, fs, a1, ft, fu int32
	var fv, fw, a2, t, a3, az, fx, fy, fz, fA, fB, fC, fD, fE, fF, a4 int32
	var u, a5, aA, fG, fH, fI, fJ, fK, fL, fM, fN, fO, a6, v, a7, aB int32
	var fP, fQ, fR, fS, fT, a8, a9, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, ba, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bb int32
	var bc, d, i, bd, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, be, bf, bg, aC, ad, gC, gD, gE int32
	var X, ae, bh, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, bi, bj int32
	var w, bk, aD, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, bl, bm, x int32
	var bn, aE, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, bo, bp int32
	var aF, af, hc, hd, he, hf, Y, hg, bq, ag, br, bs, bt, bu, aG, ah int32
	var hh, hi, hj, hk, Z, hl, bv, ai, bw, bx, j, hm, by, hn, ho, hp int32
	var hq, hr, hs, bz, bA, h, bB, ht, bC, hu, hv, aa, hw, bD, y, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, bE, bF, z, bG, aH, hI int32
	var hJ, hK, hL, hM, hN, hO, bH, bI, aI, hP, hQ, hR, hS, hT, hU, bJ int32
	var bK, hV, hW, bL, bM, A, bN, aJ, hX, hY, hZ, h0, h1, h2, h3, ab int32
	var aj, h4, aK, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, bO, bP, aL, ak, io, ip, iq, ir, N, bQ, is int32
	var al, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, am, bR, bS, aM, an, iL, iM, iN, ao, aN, bT, bU, aO int32
	var ap, iO, iP, iQ, O, aq, bV, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, i4, i5, i6 int32
	var c, i7, i8, i9, bW, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, bX, bY, bZ, b0, b1 int64
	var b2, jw, jx, b3, b4, b5, b6, jy, jz, b7, b8, b9, ca, jA, jB, k int64
	var ar, cb, cc, jC, jD, cd, jE, jF, jG, jH, ce, jI, jJ, cf, cg, jK int64
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, B, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ch, ci, ka, cj, kb, kc int64
	var kd, ke, kf, ck, kg, kh, C, ki, kj, kk, kl, km, kn, ko, kp, kq int64
	var kr, cl, cm, cn, ks, kt, ku, kv, kw, kx, ky, kz, kA, co, cp, cq int64
	var kB, kC, kD, kE, kF, cr, cs, kG, ct, kH, kI, kJ, kK, kL, kM, kN int64
	var D, kO, kP, kQ, kR, cu, cv, kS, cw, kT, kU, kV, cx, cy, kW, kX int64
	var kY, kZ, cz, P, cA, cB, cC, cD, k0, k1, cE, Q, cF, cG, cH, cI int64
	var k2, k3, cJ, R, cK, cL, cM, cN, k4, k5, cO, S, cP, cQ, cR, cS int64
	var k6, k7, cT, T, cU, cV, cW, cX, k8, k9, la, lb, lc, ld, le, lf int64
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, ly, lz, lA, lB, E, cY, lC, lD, lE, lF, lG, cZ, c0, c1 int64
	var c2, lH, lI, lJ, lK, lL, lM, c3, c4, c5, c6, lN, lO, lP, lQ, lR int64
	var lS, l, c7, as, c8, lT, lU, lV, lW, c9, da, db, lX, lY, lZ, l5 int64
	var l6, l7, l8, l9, ma, mb, dc, dd, at, de, au, mc, md, me, df, dg int64
	var mf, mg, mh, mi, mj, mk, dh, di, av, dj, aw, ml, mm, mn, dk, dl int64
	var mo, mp, n, dm, ax, dn, mq, mr, ms, mt, o, do, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, dp, dq, dr, ds, mD, mE, mF, mG, mH, mI, mJ int64
	var mK, mL, mM, mN, mO, dt, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY int64
	var mZ, du, m0, F, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc int64
	var nd, ne, nf, ng, dv, dw, nh, dx, ni, nj, nk, nl, nm, nn, no, dy int64
	var dz, np, nq, dA, nr, G, ns, aP, dB, nt, nu, aQ, nv, nw, nx, ny int64
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int64
	var dC, dD, nP, nQ, nR, nS, nT, nU, nV, dE, nW, dF, nX, nY, nZ, n0 int64
	var n1, n2, n3, n4, n5, n6, p, dG, n7, n8, n9, oa, ob, H, oc, od int64
	var oe, of, og, oh, dH, dI, oi, dJ, oj, ok, ol, om, on, oo, op, aR int64
	var oq, or, dK, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var dL, oF, I, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS int64
	var oT, oU, oV, oW, oX, dM, dN, oY, dO, oZ, o0, o1, o2, o3, J, dP int64
	var dQ, o4, o5, o6, o7, dR, dS, o8, o9, pa, pb, dT, dU, pc, dV, pd int64
	var pe, pf, dW, dX, pg, ph, pi, pj, pk, pl, dY, pm, K, pn, po, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, dZ, aS, pA, d0, pB, pC int64
	var d1, aT, d2, pD, pE, L, d3, d4, pF, pG, pH, pI, d5, d6, pJ, pK int64
	var pL, pM, d7, d8, pN, d9, pO, pP, pQ, pR, pS, pT, pU, pV, pW, aU int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, ea, eb int64
	var qb, qc, ec, qd, qe, ed, ee, qf, qg, qh, qi, qj, qk, ql, qm, ef int64
	var eg, qn, qo, eh, ei, qp, qq, qr, qs, ej, qt, qu, qv, qw, qx, qy int64
	var qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int64
	var qP, qQ, qR, qS, qT, qU, qV, qW, ek, qX, qY, qZ, aV, q0, q1, q2 int64
	var el, q3, q4, q5, aW, q6, q7, q8, ac, em, q9, ra, en, eo, rb, rc int64
	var rd, re, rf, rg, ay, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, ep int64
	var eq, er, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, es int64
	var et, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, eu, ev, U, ew, ex, ey, ez, rV, rW, eA, V, eB, eC, eD int64
	var eE, rX, rY int64
	var rZ, eF, eG, r0, r1, r2, r3, e, r4, r5, r6, r7, eH, eI, q, r8 float64
	var r9, eJ, eK, eL, sa, sb, sc, sd, se, sf, eM, eN, sg, f, sh, si float64
	var sj, sk, sl, sm, eO, sn, aX, so, eP, eQ, sp, sq, eR, sr, r, g float64
	var ss, st, su, sv, sw, eS, eT, sx, sy, sz, aY, eU, eV, sA, eW, eX float64
	var sB, aZ, sC, eY, eZ, e0, sD, e1, e2, e3, sE, sF float64
	_, _ = fs, ic
	e4 = m.G0
	a = e4 - 10400
	m.G0 = a
	if 33030144 <= uint32(a+6272) {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(b, _consts[37]))
	if uint32(e5-(a+6272)) < 131073 {
		goto J
	}
	Fn1427(m, a+6272)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
J:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = c
	e7 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if e7 != 0 {
		goto aA
	}
	rZ = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(rZ) == 0 {
		goto aB
	}
aA:
	i7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if i7&4294967167 == 67 {
		goto f
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392]))) = i9
	Fn2264(m, a+8352, a+4432)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	if 1 < uint64(bW+-1) {
		goto aC
	}
	eF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto f
	}
K:
	eA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = eA
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = V
	eB = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = eB
	eC = 4690639337077866496
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = eC
	eD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = V
	eE = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = V
	Fn1518(m, a+5728, a+4400, a+4384, a+4368, a+4352)
	b = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = rX
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = rY
	Fn3692(m, a+4336)
	b = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
L:
	f5 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	if f5 != 0 {
		goto aD
	}
	sa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	if base.I32_trunc_sat_f64_u(sa) == 0 {
		goto aE
	}
aD:
	f6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if f6 == 0 {
		goto aF
	}
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ld
	Fn1559(m, a+8352, a+3216, 370808, a+3200, 1710224, 1)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = lf
aE:
	f8 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[253])))
	if f8 != 0 {
		goto aG
	}
	sb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[252])))
	if base.I32_trunc_sat_f64_u(sb) == 0 {
		goto aH
	}
aG:
	f9 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if f9 == 0 {
		goto aI
	}
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = lj
	Fn1559(m, a+8352, a+3184, 370912, a+3168, 1710296, 1)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = ll
aH:
	gb = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	if gb != 0 {
		goto aJ
	}
	sc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	if base.I32_trunc_sat_f64_u(sc) == 0 {
		goto aK
	}
aJ:
	gc = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if gc == 0 {
		goto aL
	}
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = lp
	Fn1559(m, a+8352, a+3152, 370832, a+3136, 1710368, 1)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = lr
aK:
	if ba == 0 {
		goto aM
	}
	sd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	if base.I32_trunc_sat_f64_u(sd) == 0 {
		goto aN
	}
aM:
	ge = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if ge == 0 {
		goto aO
	}
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = lv
	Fn1559(m, a+8352, a+3120, 371048, a+3104, 1710440, 1)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = lx
aN:
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = lz
	Fn2335(m, l3, a+3088)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	bb = 7
	Fn1511(m, a+8352, bb)
	b = m.M
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = lB
	bc = 0
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	se = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	i = d + base.I32_trunc_sat_f64_u(se)
	*(*int32)(unsafe.Add(b, uint32(i)+19)) = bc
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = bc
	E = 0
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = E
	*(*int64)(unsafe.Add(b, uint32(i)+32)) = E
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = E
	*(*int64)(unsafe.Add(b, uint32(i)+48)) = E
	*(*int64)(unsafe.Add(b, uint32(i)+56)) = E
	*(*int64)(unsafe.Add(b, uint32(i)+64)) = E
	*(*int64)(unsafe.Add(b, uint32(i)+72)) = E
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(bb)
	bd = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[665])))
	if bd != 0 {
		goto aP
	}
	gh = Fn3774(m, 401960)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = base.F64_convert_i32_u(gh)
	cY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = cY
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = lE
	Fn2020(m, a+8352, a+3072, 1699928, a+3056)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
aQ:
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = lG
	cZ = 4690650607072051200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = c0
	c1 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = c1
	c2 = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = c2
	lH = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	lI = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = lI
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = lH
	Fn2277(m, a+6224, a+3040, a+3024, a+3008)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = lM
	Fn1559(m, a+8352, a+2992, 401904, a+2976, 1700000, 1)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	c3 = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = c3
	c4 = 4690650881949958144
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = c4
	c5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = c5
	c6 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = c6
	lN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	lO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = lO
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = lN
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c6
	Fn2277(m, a+6224, a+2960, a+2944, a+2928)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = lS
	Fn1559(m, a+8352, a+2912, 401912, a+2896, 1700072, 1)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = l
	c7 = 4690651156827865088
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = c7
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = as
	c8 = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = l
	lT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	lU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = lU
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = lT
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = l
	Fn2241(m, a+5984, a+2880, a+2864, a+2848, a+2832, a+2816)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	if gp != 0 {
		goto aR
	}
	sf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[268])))
	if base.I32_trunc_sat_f64_u(sf) == 0 {
		goto g
	}
aR:
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lW
	Fn2289(m, a+8352, a+2800)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c9
	Fn2276(m, a+8352, a+2784)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	if 1 < uint64(db+-1) {
		goto aS
	}
	eM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) == 1 {
		goto g
	}
M:
	ev = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = ev
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = U
	ew = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = ew
	ex = 4690654043045888000
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = ex
	ey = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = U
	ez = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = U
	Fn1515(m, a+5008, a+2752, a+2736, a+2720, a+2704)
	b = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = rV
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = rW
	Fn3692(m, a+2688)
	b = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ba = base.B2i32(cg&4294967295 == 0)
	goto L
h:
	cT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = cT
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = T
	cU = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = cU
	cV = 4690647445976121344
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = cV
	cW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = T
	cX = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = T
	Fn1515(m, a+5344, a+3376, a+3360, a+3344, a+3328)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = k9
	Fn3692(m, a+3312)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = cO
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = S
	cP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = cP
	cQ = 4690647858292981760
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = cQ
	cR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = S
	cS = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = S
	Fn1515(m, a+5232, a+3456, a+3440, a+3424, a+3408)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = k7
	Fn3692(m, a+3392)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = cJ
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = R
	cK = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = cK
	cL = 4690638512444145664
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = cL
	cM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = R
	cN = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	Fn1518(m, a+5808, a+64, a+48, a+32, a+16)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(b, uint32(a))) = k5
	Fn3692(m, a)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = jd
	je = *(*int64)(unsafe.Add(b, _consts[666]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = je
	jf = *(*int64)(unsafe.Add(b, _consts[667]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = jf
	Fn2271(m, a+6256, a+4320, a+4304)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	if fb != 0 {
		goto aT
	}
	r0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	if base.I32_trunc_sat_f64_u(r0) == 0 {
		goto aU
	}
aT:
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = jh
	Fn3806(m, a+6224, a+4288, 401472, 1710008)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = jj
aV:
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(l3))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = jp
	Fn2273(m, a+8352, a+4256)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(l4))) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = jt
	Fn2284(m, a+6208, a+4240)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	if fg != 7 {
		goto aW
	}
	r1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	if base.I32_trunc_sat_f64_u(r1) == 0 {
		goto aX
	}
aW:
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = jv
	Fn2335(m, a+8352, a+4224)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = bX
	Fn2284(m, a+6208, a+4208)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = bZ
	b0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = b0
	b1 = 4692264552702672896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = b1
	b2 = 4690647171098214400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = b2
	jw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = jx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428]))) = jw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432]))) = b1
	Fn2290(m, a+6192, a+4192, a+4176, a+4160)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	b3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = b3
	b4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = b4
	b5 = 4692264690141626368
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = b5
	b6 = 4690115832104091648
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = b6
	jy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = jy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = b5
	Fn2290(m, a+6176, a+4144, a+4128, a+4112)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = b7
	b8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = b8
	b9 = 4692264827580579840
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = b9
	ca = 4690114457714556928
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = ca
	jA = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jB = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = jA
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = b9
	Fn2290(m, a+6160, a+4096, a+4080, a+4064)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = k
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = ar
	cb = 4690118168566300672
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = cb
	cc = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = k
	jC = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jD = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = jC
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = k
	Fn2241(m, a+6144, a+4048, a+4032, a+4016, a+4000, a+3984)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = cd
	fn = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	if fn != 0 {
		goto O
	}
	r2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	if base.I32_trunc_sat_f64_u(r2) != 0 {
		goto O
	}
	ba = 1
	goto L
aC:
	if bW == 0 {
		goto K
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = jb
	e9 = Fn3680(m, a+4416)
	b = m.M
	if e9 == 0 {
		goto K
	}
	goto f
aU:
	jk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[450]))) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[451]))) = jl
	Fn2266(m, a+6240, a+4272)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto aV
aX:
	cE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = cE
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = Q
	cF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = cF
	cG = 4690123941002346496
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = cG
	cH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = Q
	cI = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	Fn1515(m, a+5648, a+144, a+128, a+112, a+96)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k3
	Fn3692(m, a+80)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = jF
	Fn2370(m, a+6112, a+3968)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	if fp != 7 {
		goto aY
	}
	r3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	if base.I32_trunc_sat_f64_u(r3) == 0 {
		goto P
	}
aY:
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jH
	a0 = 0
	fq = Fn3786(m, a+3952, a0, a0)
	b = m.M
	if fq != 0 {
		goto P
	}
	ce = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = ce
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = jJ
	cf = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ce
	Fn2240(m, a+6128, a+3936, a+3920)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	s = *(*int32)(unsafe.Add(b, _consts[26]))
	W = base.I32_wrap_i64(cg)
	fs = base.B2i32(W != 72)
	a1 = W & -129
	e = float64(0)
aZ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = e
	if W != 72 {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = 1
	r4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	ft = *(*int32)(unsafe.Add(b, uint32(s+base.I32_trunc_sat_f64_u(r4))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = base.F64_convert_i32_u(ft)
a1:
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	if jO != 1 {
		goto Q
	}
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	if jP != 1 {
		goto Q
	}
	r5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	r6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	if base.F64_lt(r5, r6) != 0 {
		goto R
	}
	goto N
P:
	cz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = cz
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = P
	cA = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = cA
	cB = 4690647445976121344
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = cB
	cC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = P
	cD = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = P
	Fn1515(m, a+5456, a+3296, a+3280, a+3264, a+3248)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = k1
	Fn3692(m, a+3232)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = jL
	Fn2465(m, a+8352, a+3904)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = jN
	goto a1
R:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = e
	if W != 72 {
		goto a2
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto S
	}
	t = base.I32_trunc_sat_f64_u(e)
a3:
	if 2147483646 < uint32(t) {
		goto T
	}
	if base.F64_ne(e, base.F64_convert_i32_u(t)) != 0 {
		goto T
	}
	r7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	a3 = base.I32_trunc_sat_f64_u(r7)
	az = s + a3
	fx = *(*int32)(unsafe.Add(b, uint32(az)))
	if uint32(fx) <= uint32(t) {
		goto j
	}
	fy = *(*int32)(unsafe.Add(b, uint32(az)+8))
	if uint32(fy) <= uint32(t) {
		goto j
	}
	fz = *(*int32)(unsafe.Add(b, uint32(az)+4))
	B = *(*int64)(unsafe.Add(b, uint32(s+fz+t<<3)))
	if B == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(B) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = B
k:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = ci
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = ka
	if base.I32_wrap_i64(ci) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = base.F64_convert_i32_u(a3)
	cj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cj
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = kb
	Fn2157(m, a+6064, a+3760, t)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
a5:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = kd
l:
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = kf
	Fn2283(m, a+8352, a+3744)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	if 1 < uint64(ck+-1) {
		goto a6
	}
	eH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) == 1 {
		goto U
	}
	goto h
Q:
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = jT
	fv = Fn3800(m, a+3888, a+3872)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != -1 {
		goto N
	}
	goto R
j:
	ch = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = ch
	goto k
a2:
	if a1 != 67 {
		goto a7
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = j1
	Fn1679(m, a+8352, a+3824, a+3808)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = j3
	goto l
S:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a8
	}
	a2 = 0
a9:
	t = a2
	goto a3
a8:
	a2 = -1
	goto a9
T:
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = jX
	Fn2471(m, a+6080, a+3792, a+3776)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto l
a4:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto k
a7:
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = j7
	Fn2471(m, a+8352, a+3856, a+3840)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = j9
	goto l
U:
	if base.F64_gt(e, float64(0)) == 0 {
		goto ba
	}
	q = float64(0)
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = q
	if W != 72 {
		goto bc
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto V
	}
	u = base.I32_trunc_sat_f64_u(q)
bd:
	if 2147483646 < uint32(u) {
		goto W
	}
	if base.F64_ne(q, base.F64_convert_i32_u(u)) != 0 {
		goto W
	}
	r8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	a5 = base.I32_trunc_sat_f64_u(r8)
	aA = s + a5
	fG = *(*int32)(unsafe.Add(b, uint32(aA)))
	if uint32(fG) <= uint32(u) {
		goto m
	}
	fH = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if uint32(fH) <= uint32(u) {
		goto m
	}
	fI = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	C = *(*int64)(unsafe.Add(b, uint32(s+fI+u<<3)))
	if C == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(C) {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = C
n:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = cs
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = kG
	if base.I32_wrap_i64(cs) != 0 {
		goto bf
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = base.F64_convert_i32_u(a5)
	ct = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ct
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = kH
	Fn2157(m, a+8352, a+3552, u)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = kJ
bf:
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = kL
bg:
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = kN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = e
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		v = base.I32_trunc_sat_f64_u(e)
		goto bh
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto bi
	}
	a6 = 0
bj:
	v = a6
bh:
	if 2147483646 < uint32(v) {
		goto X
	}
	if base.F64_ne(e, base.F64_convert_i32_u(v)) != 0 {
		goto X
	}
	r9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	a7 = base.I32_trunc_sat_f64_u(r9)
	aB = s + a7
	fP = *(*int32)(unsafe.Add(b, uint32(aB)))
	if uint32(fP) <= uint32(v) {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(b, uint32(aB)+8))
	if uint32(fQ) <= uint32(v) {
		goto o
	}
	fR = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	D = *(*int64)(unsafe.Add(b, uint32(s+fR+v<<3)))
	if D == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(D) {
		goto bk
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = D
p:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = cv
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = kS
	if base.I32_wrap_i64(cv) != 0 {
		goto bl
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = base.F64_convert_i32_u(a7)
	cw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = cw
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = kT
	Fn2157(m, a+6016, a+3504, v)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
bl:
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = kV
q:
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	eK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	if cy != 1 {
		goto bm
	}
	if cx != 1 {
		goto d
	}
	if base.F64_eq(eJ, eK) != 0 {
		goto i
	}
d:
	eL = base.F64_add(q, float64(1))
	if base.F64_lt(eL, e) != 0 {
		q = eL
		goto bb
	}
ba:
	e = base.F64_add(e, float64(1))
	goto aZ
a6:
	if ck == 0 {
		goto h
	}
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = kh
	fF = Fn3680(m, a+3728)
	b = m.M
	if fF == 0 {
		goto h
	}
	goto U
m:
	cr = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = cr
	goto n
bc:
	if a1 == 67 {
		goto bn
	}
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = kr
	Fn2471(m, a+8352, a+3712, a+3696)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = e
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = cm
	cn = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = cn
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = ku
	Fn2471(m, a+8352, a+3680, a+3664)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = kw
	goto q
V:
	if base.F64_gt(q, float64(0)) != 0 {
		goto bo
	}
	a4 = 0
bp:
	u = a4
	goto bd
bo:
	a4 = -1
	goto bp
W:
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = kl
	Fn2471(m, a+8352, a+3584, a+3568)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = kn
	goto bg
be:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto n
bn:
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = kA
	Fn1679(m, a+8352, a+3648, a+3632)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = e
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = cp
	cq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = cq
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = kD
	Fn1679(m, a+8352, a+3616, a+3600)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = kF
	goto q
bi:
	a6 = -1
	goto bj
o:
	cu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = cu
	goto p
X:
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = kR
	Fn2471(m, a+6032, a+3536, a+3520)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto q
bk:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto p
bm:
	a8 = base.I32_wrap_i64(cx)
	a9 = base.I32_wrap_i64(cy)
	if a9&-129 != 67 {
		goto bq
	}
	if a8&-129 == 67 {
		goto br
	}
bq:
	if a9 != a8 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(eJ) != base.I32_trunc_sat_f64_u(eK) {
		goto d
	}
	goto i
br:
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = kZ
	fU = Fn3787(m, a+3488, a+3472)
	b = m.M
	if fU != 0 {
		goto i
	}
	goto d
Y:
	hb = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	if hb != 7 {
		goto Z
	}
	so = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	if base.I32_trunc_sat_f64_u(so) != 0 {
		goto Z
	}
	bo = int32(*(*uint8)(unsafe.Add(b, _consts[668])))
	bp = int32(*(*uint16)(unsafe.Add(b, uint32(bo<<1)+uint32(_consts[669]))))
	aF = bo * 12
	af = *(*int32)(unsafe.Add(b, uint32(aF)+uint32(_consts[670])))
	hc = *(*int32)(unsafe.Add(b, uint32(aF)+uint32(_consts[671])))
	if uint32(hc) <= uint32(af) {
		goto bs
	}
	*(*int32)(unsafe.Add(b, uint32(aF)+uint32(_consts[670]))) = af + bp
	hd = *(*int32)(unsafe.Add(b, _consts[672]))
	he = 72
	*(*uint8)(unsafe.Add(b, uint32(hd+int32(uint32(af)>>4)))) = uint8(he)
	Y = af
bt:
	hg = 0
	bq = *(*int32)(unsafe.Add(b, _consts[26]))
	ag = bq + Y
	*(*int32)(unsafe.Add(b, uint32(ag)+12)) = hg
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = 4
	br = Y + 16
	*(*int32)(unsafe.Add(b, uint32(ag)+4)) = br
	*(*int32)(unsafe.Add(b, uint32(ag))) = 0
	base.MemoryFill(m, bq+br, int32(0), int32(32))
	bs = 0
	*(*int32)(unsafe.Add(b, uint32(d+Y))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = 72
	eP = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = eP
	bt = int32(*(*uint8)(unsafe.Add(b, _consts[668])))
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(bt<<1)+uint32(_consts[669]))))
	aG = bt * 12
	ah = *(*int32)(unsafe.Add(b, uint32(aG)+uint32(_consts[670])))
	hh = *(*int32)(unsafe.Add(b, uint32(aG)+uint32(_consts[671])))
	if uint32(hh) <= uint32(ah) {
		goto bu
	}
	*(*int32)(unsafe.Add(b, uint32(aG)+uint32(_consts[670]))) = ah + bu
	hi = *(*int32)(unsafe.Add(b, _consts[672]))
	hj = 72
	*(*uint8)(unsafe.Add(b, uint32(hi+int32(uint32(ah)>>4)))) = uint8(hj)
	Z = ah
bv:
	hl = 0
	bv = *(*int32)(unsafe.Add(b, _consts[26]))
	ai = bv + Z
	*(*int32)(unsafe.Add(b, uint32(ai)+12)) = hl
	*(*int32)(unsafe.Add(b, uint32(ai)+8)) = 4
	bw = Z + 16
	*(*int32)(unsafe.Add(b, uint32(ai)+4)) = bw
	*(*int32)(unsafe.Add(b, uint32(ai))) = bs
	base.MemoryFill(m, bv+bw, int32(0), int32(32))
	*(*int32)(unsafe.Add(b, uint32(d+Z))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = 72
	eQ = base.F64_convert_i32_u(Z)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = eQ
	bx = 5
	Fn1511(m, a+8352, bx)
	b = m.M
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = nO
	sp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	j = d + base.I32_trunc_sat_f64_u(sp)
	hm = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(hm)
	*(*int32)(unsafe.Add(b, uint32(j)+17)) = -1022932920
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4690119680394788864
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = eP
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = eQ
	dC = 0
	*(*int64)(unsafe.Add(b, uint32(j)+48)) = dC
	*(*int64)(unsafe.Add(b, uint32(j)+56)) = dC
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(bx)
	by = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[673])))
	if by != 0 {
		goto bw
	}
	hn = Fn3774(m, 402480)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = base.F64_convert_i32_u(hn)
	dD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dD
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = nR
	Fn2020(m, a+8352, a+2064, 1700504, a+2048)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
bx:
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = nS
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = nV
	Fn3806(m, a+8352, a+2032, 371368, 1710800)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = dE
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = nW
	sq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	dF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = dF
	if base.I32_wrap_i64(dE) != 72 {
		goto by
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	hq = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sq))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(hq)
bz:
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = n4
	Fn2466(m, a+8336, a+2000, a+1984, a+1968)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
Z:
	bz = Fn3774(m, 402536)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = 72
	eR = base.F64_convert_i32_u(bz)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = eR
	bA = 8
	Fn1511(m, a+8352, bA)
	b = m.M
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = n6
	sr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	h = d + base.I32_trunc_sat_f64_u(sr)
	bB = 0
	*(*int32)(unsafe.Add(b, uint32(h)+17)) = bB
	ht = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(ht)
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bB
	p = 0
	*(*int64)(unsafe.Add(b, uint32(h)+32)) = p
	*(*int64)(unsafe.Add(b, uint32(h)+40)) = p
	*(*int64)(unsafe.Add(b, uint32(h)+48)) = p
	*(*int64)(unsafe.Add(b, uint32(h)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(h)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(h)+72)) = p
	*(*int64)(unsafe.Add(b, uint32(h)+80)) = p
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = p
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(bA)
	bC = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[674])))
	if bC != 0 {
		goto bA
	}
	hu = Fn3774(m, 402608)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = base.F64_convert_i32_u(hu)
	dG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dG
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = n9
	Fn2020(m, a+8352, a+1952, 1700576, a+1936)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
bB:
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = ob
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 0
	aa = d + bz
	hw = *(*int32)(unsafe.Add(b, uint32(aa)))
	if hw == 0 {
		goto bC
	}
	r = float64(0)
bD:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = r
	if base.F64_gt(r, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	y = base.I32_trunc_sat_f64_u(r)
bE:
	if 2147483646 < uint32(y) {
		goto ab
	}
	if base.F64_ne(r, base.F64_convert_i32_u(y)) != 0 {
		goto ab
	}
	hx = *(*int32)(unsafe.Add(b, uint32(aa)))
	if uint32(hx) <= uint32(y) {
		goto r
	}
	hy = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(hy) <= uint32(y) {
		goto r
	}
	hz = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+hz+y<<3)))
	if H == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(H) {
		goto bF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = H
s:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = dI
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = oi
	if base.I32_wrap_i64(dI) != 0 {
		goto bG
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334]))) = eR
	dJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dJ
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = oj
	Fn2157(m, a+8352, a+1888, y)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = ol
bG:
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = om
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = on
bH:
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = op
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = aR
	g = float64(0)
bI:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = g
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = or
	Fn3806(m, a+8352, a+1872, 371168, 1710872)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = dK
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = os
	if base.I32_wrap_i64(dK) != 72 {
		goto bJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = 1
	ss = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	hD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ss))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(hD)
bK:
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	if ox != 1 {
		goto ac
	}
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	if oy != 1 {
		goto ac
	}
	st = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	su = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	if base.F64_lt(st, su) != 0 {
		goto ad
	}
bL:
	ab = 7
	aj = 0
bM:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	if 1 < uint64(d2+-1) {
		goto bN
	}
	eU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) == 1 {
		goto ae
	}
t:
	aU = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))))
	ic = base.B2i32(aU != 1)
	if aU != 1 {
		goto bO
	}
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = pZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = p0
	Fn1759(m, a+8352, a+1280, a+1264)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = p2
bP:
	ig = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	if ig != 0 {
		goto bQ
	}
	sA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	if base.I32_trunc_sat_f64_u(sA) == 0 {
		goto u
	}
bQ:
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = p9
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = qa
	Fn2370(m, a+8352, a+1248)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = eb
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = qb
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = qc
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ea
	Fn2286(m, a+5856, a+1232, a+1216)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	if 1 < uint64(ec+-1) {
		goto bR
	}
	eW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto af
	}
ag:
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = qo
	Fn3806(m, a+8352, a+1120, 371168, 1711088)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = eh
	in = 2
	bO = int32(*(*uint8)(unsafe.Add(b, _consts[675])))
	bP = int32(*(*uint16)(unsafe.Add(b, uint32(bO<<1)+uint32(_consts[669]))))
	aL = bO * 12
	ak = *(*int32)(unsafe.Add(b, uint32(aL)+uint32(_consts[670])))
	io = *(*int32)(unsafe.Add(b, uint32(aL)+uint32(_consts[671])))
	if uint32(io) <= uint32(ak) {
		goto bS
	}
	*(*int32)(unsafe.Add(b, uint32(aL)+uint32(_consts[670]))) = ak + bP
	ip = *(*int32)(unsafe.Add(b, _consts[672]))
	iq = 72
	*(*uint8)(unsafe.Add(b, uint32(ip+int32(uint32(ak)>>4)))) = uint8(iq)
	N = ak
bT:
	bQ = 0
	is = *(*int32)(unsafe.Add(b, _consts[26]))
	al = is + N
	*(*int32)(unsafe.Add(b, uint32(al)+12)) = bQ
	*(*int32)(unsafe.Add(b, uint32(al)+8)) = in
	*(*int32)(unsafe.Add(b, uint32(al)+4)) = N + 16
	*(*int32)(unsafe.Add(b, uint32(al))) = bQ
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = qq
	Fn3768(m, N, 0, a+1104)
	b = m.M
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = qr
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = qs
	Fn3768(m, N, 1, a+1088)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(N)
	sB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	it = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	ej = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = ej
	if it != 72 {
		goto bU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	iu = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sB))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(iu)
bV:
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = qv
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = qw
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = qx
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = qy
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = qA
	Fn2466(m, a+8336, a+1056, a+1040, a+1024)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
u:
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = qB
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = qC
	ix = Fn3786(m, a+1008, 560, 4)
	b = m.M
	if ix == 0 {
		goto ah
	}
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = qD
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = qE
	iy = Fn3786(m, a+992, 401944, 2)
	b = m.M
	if iy != 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = 0
ah:
	if aU != 1 {
		goto bW
	}
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = qF
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = qH
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = qJ
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = qK
	Fn1764(m, a+8352, a+928, a+912, a+896)
	b = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = qM
bX:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = 1
	aZ = base.F64_add(r, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = aZ
	iB = *(*int32)(unsafe.Add(b, uint32(aa)))
	if base.F64_lt(aZ, base.F64_convert_i32_u(iB)) != 0 {
		r = aZ
		goto bD
	}
bC:
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = qW
	Fn3806(m, a+8352, a+880, 371152, 1711160)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = ek
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = qX
	if base.I32_wrap_i64(ek) != 72 {
		goto bY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = 1
	sC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	iD = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sC))))
	eY = base.F64_convert_i32_u(iD)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = eY
	e0 = eY
bZ:
	if base.F64_eq(e0, float64(0)) != 0 {
		goto ai
	}
b:
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = rA
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = rC
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = rD
	Fn2335(m, a+8352, a+560)
	b = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = et
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = rE
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = rF
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = es
	Fn1559(m, a+8352, a+544, 401472, a+528, 1700648, 1)
	b = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	rG = *(*int64)(unsafe.Add(b, _consts[666]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553]))) = rG
	rH = *(*int64)(unsafe.Add(b, _consts[667]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552]))) = rH
	rI = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))))
	if 33030144 <= uint32(a+8352) {
		goto aj
	}
	iW = *(*int32)(unsafe.Add(b, _consts[37]))
	if uint32(iW-(a+8352)) < 131073 {
		goto aj
	}
	Fn1427(m, a+8352)
	b = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
aj:
	if rI == 0 {
		goto b0
	}
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = rK
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = rM
	Fn1559(m, a+8336, a+512, 401456, a+496, 1711448, 1)
	b = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(b, _consts[676]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = rN
	rO = *(*int64)(unsafe.Add(b, _consts[677]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = rO
	rP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	rQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = rS
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = rQ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = rP
	Fn2226(m, a+8336, a+480, a+464, a+448)
	b = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if i0 == 0 {
		goto b1
	}
	rT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = rT
	rU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = rU
b2:
	m.G0 = a + 10400
	return
aF:
	Fn3694(m, 42, 363568)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn3694(m, 42, 363568)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn3694(m, 42, 363568)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn3694(m, 42, 363568)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(bd)
	goto aQ
g:
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = lZ
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = l7
	Fn1559(m, a+8352, a+2672, 401920, a+2656, 1700144, 1)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = mb
	gu = Fn3774(m, 402320)
	b = m.M
	dc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = dc
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = base.F64_convert_i32_u(gu)
	dd = 4690654592801701888
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = dd
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = at
	de = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = at
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = au
	mc = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = md
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = dc
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = me
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = au
	Fn2241(m, a+8352, a+2640, a+2624, a+2608, a+2592, a+2576)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = dg
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = mg
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = df
	Fn1559(m, a+8352, a+2560, 401928, a+2544, 1700216, 1)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = mk
	gx = Fn3774(m, 402400)
	b = m.M
	dh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = dh
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = base.F64_convert_i32_u(gx)
	di = 4690656242069143552
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = di
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = av
	dj = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = av
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361]))) = aw
	ml = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = mm
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = dh
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = mn
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aw
	Fn2241(m, a+8352, a+2528, a+2512, a+2496, a+2480, a+2464)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = dl
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = mp
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dk
	Fn1559(m, a+8352, a+2448, 401936, a+2432, 1700288, 1)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = n
	dm = 4690657479019724800
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362]))) = dm
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = ax
	dn = 4690645796708679680
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = n
	mq = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	mr = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = mr
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = mq
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = n
	Fn2241(m, a+5968, a+2416, a+2400, a+2384, a+2368, a+2352)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	if gB != 0 {
		goto b3
	}
	sg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[267])))
	if base.I32_trunc_sat_f64_u(sg) == 0 {
		goto b4
	}
b3:
	be = int32(*(*uint8)(unsafe.Add(b, _consts[675])))
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(be<<1)+uint32(_consts[669]))))
	aC = be * 12
	ad = *(*int32)(unsafe.Add(b, uint32(aC)+uint32(_consts[670])))
	gC = *(*int32)(unsafe.Add(b, uint32(aC)+uint32(_consts[671])))
	if uint32(gC) <= uint32(ad) {
		goto b5
	}
	*(*int32)(unsafe.Add(b, uint32(aC)+uint32(_consts[670]))) = ad + bg
	gD = *(*int32)(unsafe.Add(b, _consts[672]))
	*(*uint8)(unsafe.Add(b, uint32(gD+int32(uint32(ad)>>4)))) = uint8(bf)
	X = ad
b6:
	ae = d + X
	*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ae)+4)) = X + 16
	bh = 0
	*(*int32)(unsafe.Add(b, uint32(ae))) = bh
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = mt
	Fn3768(m, X, bh, a+2336)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ae))) = 1
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368]))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = o
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = base.F64_convert_i32_u(X)
	do = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = o
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = mv
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = do
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = mw
	Fn1657(m, a+8352, a+2320, a+2304, a+2288, a+2272)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = my
b4:
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = mC
	Fn1559(m, a+8352, a+2256, 401944, a+2240, 1700360, 1)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = dp
	dq = 4690657753897631744
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = dq
	dr = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = dr
	ds = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = ds
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	mG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = mG
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = mF
	Fn2277(m, a+6224, a+2224, a+2208, a+2192)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = mK
	Fn1559(m, a+8352, a+2176, 401952, a+2160, 1700432, 1)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = mM
	Fn2284(m, a+6208, a+2144)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = 0
	f = float64(0)
b7:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = f
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = mO
	Fn3806(m, a+8352, a+2128, 371368, 1710512)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = dt
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = mP
	if base.I32_wrap_i64(dt) != 72 {
		goto b8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = 1
	sh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	gL = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sh))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = base.F64_convert_i32_u(gL)
b9:
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	if mS != 1 {
		goto ak
	}
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	if mT != 1 {
		goto ak
	}
	si = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	sj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	if base.F64_lt(si, sj) != 0 {
		goto al
	}
	goto Y
aS:
	if db == 0 {
		goto M
	}
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = lY
	gs = Fn3680(m, a+2768)
	b = m.M
	if gs == 0 {
		goto M
	}
	goto g
b5:
	gE = Fn3696(m, bg, bf)
	b = m.M
	X = gE
	goto b6
b8:
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = mR
	Fn2465(m, a+6096, a+2112)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto b9
al:
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = mZ
	Fn3806(m, a+8352, a+432, 371368, 1710584)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = du
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = m0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = f
	bi = base.I32_wrap_i64(du)
	if bi != 72 {
		goto ca
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto am
	}
	w = base.I32_trunc_sat_f64_u(f)
cb:
	if 2147483646 < uint32(w) {
		goto an
	}
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto an
	}
	sk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	bk = base.I32_trunc_sat_f64_u(sk)
	aD = d + bk
	gQ = *(*int32)(unsafe.Add(b, uint32(aD)))
	if uint32(gQ) <= uint32(w) {
		goto v
	}
	gR = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	if uint32(gR) <= uint32(w) {
		goto v
	}
	gS = *(*int32)(unsafe.Add(b, uint32(aD)+4))
	F = *(*int64)(unsafe.Add(b, uint32(d+gS+w<<3)))
	if F == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(F) {
		goto cc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = F
w:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = dw
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = nh
	if base.I32_wrap_i64(dw) != 0 {
		goto cd
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = base.F64_convert_i32_u(bk)
	dx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dx
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ni
	Fn2157(m, a+8352, a+320, w)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = nk
cd:
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = nm
x:
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = no
	Fn3806(m, a+8352, a+304, 371144, 1710656)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dy
	gY = Fn3786(m, a+288, 371136, 1)
	b = m.M
	if gY == 0 {
		goto ce
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = nq
	Fn3806(m, a+8352, a+272, 371368, 1710728)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = dA
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = nr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = f
	bl = base.I32_wrap_i64(dA)
	if bl != 72 {
		goto cf
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	x = base.I32_trunc_sat_f64_u(f)
cg:
	if 2147483646 < uint32(x) {
		goto ap
	}
	if base.F64_ne(f, base.F64_convert_i32_u(x)) != 0 {
		goto ap
	}
	sl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	bn = base.I32_trunc_sat_f64_u(sl)
	aE = d + bn
	g0 = *(*int32)(unsafe.Add(b, uint32(aE)))
	if uint32(g0) <= uint32(x) {
		goto e
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(aE)+8))
	if uint32(g1) <= uint32(x) {
		goto e
	}
	g2 = *(*int32)(unsafe.Add(b, uint32(aE)+4))
	G = *(*int64)(unsafe.Add(b, uint32(d+g2+x<<3)))
	if G == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(G) {
		goto ch
	}
	aQ = 1
	aX = base.F64_reinterpret_i64(G)
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = aQ
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = aX
y:
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = nM
ce:
	f = base.F64_add(f, float64(1))
	goto b7
ak:
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = mX
	gN = Fn3800(m, a+2096, a+2080)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != -1 {
		goto Y
	}
	goto al
v:
	dv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = dv
	goto w
ca:
	if bi&-129 != 67 {
		goto ci
	}
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = m8
	Fn1679(m, a+8352, a+384, a+368)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = na
	goto x
am:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cj
	}
	bj = 0
ck:
	w = bj
	goto cb
cj:
	bj = -1
	goto ck
an:
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = m4
	Fn2471(m, a+6048, a+352, a+336)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto x
cc:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto w
ci:
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ne
	Fn2471(m, a+8352, a+416, a+400)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = ng
	goto x
cf:
	if bl&-129 != 67 {
		goto cl
	}
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = nC
	Fn1679(m, a+8352, a+224, a+208)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = nE
	goto y
ao:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cm
	}
	bm = 0
cn:
	x = bm
	goto cg
cm:
	bm = -1
	goto cn
ap:
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = nv
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ny
	Fn2471(m, a+5920, a+192, a+176)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto y
e:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = base.F64_convert_i32_u(bn)
	dB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dB
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = nt
	Fn2157(m, a+8352, a+160, x)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	sn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	aQ = nu
	aX = sn
	goto aq
ch:
	if G&4398046511104 == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	sm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	aP = ns
	eO = sm
cp:
	if base.I32_wrap_i64(aP) != 0 {
		aQ = aP
		aX = eO
		goto aq
	}
	goto e
co:
	aP = int64(uint64(G)>>43) & 255
	eO = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto cp
cl:
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = nI
	Fn2471(m, a+8352, a+256, a+240)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = nK
	goto y
bs:
	hf = Fn3696(m, bp, 72)
	b = m.M
	Y = hf
	goto bt
bu:
	hk = Fn3696(m, bu, 72)
	b = m.M
	Z = hk
	goto bv
bw:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(by)
	goto bx
by:
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = nY
	Fn2465(m, a+8352, a+2016)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto bz
bA:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(bC)
	goto bB
aa:
	if base.F64_gt(r, float64(0)) != 0 {
		goto cq
	}
	bD = 0
cr:
	y = bD
	goto bE
cq:
	bD = -1
	goto cr
r:
	dH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = dH
	goto s
ab:
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = oe
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = of
	Fn1759(m, a+8352, a+1920, a+1904)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = og
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = oh
	goto bH
bF:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto s
bJ:
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ou
	Fn2465(m, a+8352, a+1856)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = ow
	goto bK
ad:
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = oE
	Fn3806(m, a+8352, a+1808, 371168, 1710944)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = dL
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = oF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = g
	bE = base.I32_wrap_i64(dL)
	if bE != 72 {
		goto cs
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	z = base.I32_trunc_sat_f64_u(g)
ct:
	if 2147483646 < uint32(z) {
		goto as
	}
	if base.F64_ne(g, base.F64_convert_i32_u(z)) != 0 {
		goto as
	}
	sv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	bG = base.I32_trunc_sat_f64_u(sv)
	aH = d + bG
	hI = *(*int32)(unsafe.Add(b, uint32(aH)))
	if uint32(hI) <= uint32(z) {
		goto z
	}
	hJ = *(*int32)(unsafe.Add(b, uint32(aH)+8))
	if uint32(hJ) <= uint32(z) {
		goto z
	}
	hK = *(*int32)(unsafe.Add(b, uint32(aH)+4))
	I = *(*int64)(unsafe.Add(b, uint32(d+hK+z<<3)))
	if I == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(I) {
		goto cu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = I
A:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = dN
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = oY
	if base.I32_wrap_i64(dN) != 0 {
		goto cv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = base.F64_convert_i32_u(bG)
	dO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dO
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = oZ
	Fn2157(m, a+8352, a+1696, z)
	b = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = o0
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = o1
cv:
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = o3
B:
	bH = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	if bH != 72 {
		goto cw
	}
	sw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	bI = base.I32_trunc_sat_f64_u(sw)
	aI = d + bI
	hP = *(*int32)(unsafe.Add(b, uint32(aI)))
	if hP == 0 {
		goto C
	}
	hQ = *(*int32)(unsafe.Add(b, uint32(aI)+8))
	if hQ == 0 {
		goto C
	}
	hR = *(*int32)(unsafe.Add(b, uint32(aI)+4))
	J = *(*int64)(unsafe.Add(b, uint32(d+hR)))
	if J == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(J) {
		goto cx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = J
D:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = dU
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = pc
	if base.I32_wrap_i64(dU) != 0 {
		goto cy
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[333]))) = base.F64_convert_i32_u(bI)
	dV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dV
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = pd
	Fn2157(m, a+5936, a+1616, 0)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
cy:
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = pf
at:
	eS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	eT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	if dX != 1 {
		goto cz
	}
	if dW != 1 {
		goto c
	}
	if base.F64_ne(eS, eT) != 0 {
		goto c
	}
au:
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = pl
	Fn3806(m, a+8352, a+1568, 371168, 1711016)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = dY
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = pm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = g
	bL = base.I32_wrap_i64(dY)
	if bL != 72 {
		goto cA
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto av
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto av
	}
	A = base.I32_trunc_sat_f64_u(g)
cB:
	if 2147483646 < uint32(A) {
		goto aw
	}
	if base.F64_ne(g, base.F64_convert_i32_u(A)) != 0 {
		goto aw
	}
	sx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	bN = base.I32_trunc_sat_f64_u(sx)
	aJ = d + bN
	hX = *(*int32)(unsafe.Add(b, uint32(aJ)))
	if uint32(hX) <= uint32(A) {
		goto E
	}
	hY = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	if uint32(hY) <= uint32(A) {
		goto E
	}
	hZ = *(*int32)(unsafe.Add(b, uint32(aJ)+4))
	K = *(*int64)(unsafe.Add(b, uint32(d+hZ+A<<3)))
	if K == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(K) {
		goto cC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = K
F:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = aS
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = pA
	if base.I32_wrap_i64(aS) != 0 {
		d1 = aS
		goto cD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = base.F64_convert_i32_u(bN)
	d0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d0
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = pB
	Fn2157(m, a+5824, a+1456, A)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	d1 = pC
cD:
	sz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[262])))
	aT = d1
	aY = sz
cE:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = aT
	ab = base.I32_wrap_i64(aT)
	aj = base.I32_trunc_sat_f64_u(aY)
	goto bM
ac:
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = oA
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = oC
	hF = Fn3800(m, a+1840, a+1824)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF != -1 {
		goto bL
	}
	goto ad
z:
	dM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = dM
	goto A
cs:
	if bE&-129 != 67 {
		goto cF
	}
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = oP
	Fn1679(m, a+8352, a+1760, a+1744)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = oR
	goto B
ar:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cG
	}
	bF = 0
cH:
	z = bF
	goto ct
cG:
	bF = -1
	goto cH
as:
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = oI
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = oJ
	Fn2471(m, a+8352, a+1728, a+1712)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = oK
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = oL
	goto B
cu:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto A
cF:
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = oU
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = oV
	Fn2471(m, a+8352, a+1792, a+1776)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = oW
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = oX
	goto B
C:
	dT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = dT
	goto D
cw:
	if bH&-129 != 67 {
		goto cI
	}
	dP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = dP
	dQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = dQ
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = o5
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dQ
	Fn1679(m, a+8352, a+1648, a+1632)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = o6
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = o7
	goto at
cx:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto D
cI:
	dR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = dR
	dS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = dS
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = o9
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dS
	Fn2471(m, a+8352, a+1680, a+1664)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = pa
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = pb
	goto at
c:
	g = base.F64_add(g, float64(1))
	goto bI
cz:
	bJ = base.I32_wrap_i64(dW)
	bK = base.I32_wrap_i64(dX)
	if bK&-129 != 67 {
		goto cJ
	}
	if bJ&-129 == 67 {
		goto cK
	}
cJ:
	if bK != bJ {
		goto c
	}
	if base.I32_trunc_sat_f64_u(eS) == base.I32_trunc_sat_f64_u(eT) {
		goto au
	}
	goto c
cK:
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ph
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = pj
	hV = Fn3787(m, a+1600, a+1584)
	b = m.M
	if hV == 0 {
		goto c
	}
	goto au
E:
	dZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = dZ
	goto F
G:
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	sy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	aT = pz
	aY = sy
	goto cE
cA:
	if bL&-129 != 67 {
		goto cL
	}
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = pt
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = pu
	Fn1679(m, a+8352, a+1520, a+1504)
	b = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto G
av:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cM
	}
	bM = 0
cN:
	A = bM
	goto cB
cM:
	bM = -1
	goto cN
aw:
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = po
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = pq
	Fn2471(m, a+8352, a+1488, a+1472)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto G
cC:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto F
cL:
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = pv
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = pw
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = px
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = py
	Fn2471(m, a+8352, a+1552, a+1536)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto G
ae:
	if ab != 72 {
		goto cO
	}
	aK = d + aj
	h5 = *(*int32)(unsafe.Add(b, uint32(aK)))
	if uint32(h5) < 2 {
		goto H
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(aK)+8))
	if uint32(h6) <= 1 {
		goto H
	}
	h7 = *(*int32)(unsafe.Add(b, uint32(aK)+4))
	L = *(*int64)(unsafe.Add(b, uint32(d+h7)+8))
	if L == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(L) {
		goto cP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = L
I:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = d8
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = pN
	if base.I32_wrap_i64(d8) != 0 {
		goto cQ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = base.F64_convert_i32_u(aj)
	d9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = d9
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = pO
	Fn2157(m, a+8352, a+1360, 1)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = pQ
cQ:
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = pS
ax:
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = pV
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = pW
	Fn2286(m, a+5856, a+1344, a+1328)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto t
bN:
	if d2 == 0 {
		goto t
	}
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = pE
	h4 = Fn3680(m, a+1440)
	b = m.M
	if h4 == 0 {
		goto t
	}
	goto ae
H:
	d7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = d7
	goto I
cO:
	if ab&-129 != 67 {
		goto cR
	}
	d3 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = d3
	d4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = d4
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = pG
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = d4
	Fn1679(m, a+8352, a+1392, a+1376)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = pH
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = pI
	goto ax
cP:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto I
cR:
	d5 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = d5
	d6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = d6
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = pJ
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = pK
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = d6
	Fn2471(m, a+8352, a+1424, a+1408)
	b = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = pM
	goto ax
bO:
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = p3
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = p5
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = p6
	Fn1759(m, a+8352, a+1312, a+1296)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = p7
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = p8
	goto bP
af:
	if ab == 72 {
		goto cS
	}
	if ab == 0 {
		goto cT
	}
	ed = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = ed
	ee = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387]))) = ee
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = qg
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ee
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = qi
	Fn1764(m, a+8352, a+1168, a+1152, a+1136)
	b = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = qk
	goto u
bR:
	if ec == 0 {
		goto ag
	}
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = qd
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = qe
	ij = Fn3680(m, a+1200)
	b = m.M
	if ij == 0 {
		goto ag
	}
	goto af
cT:
	Fn3694(m, 42, 363568)
	b = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = qm
	Fn3771(m, aj, 1, a+1184)
	b = m.M
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = ef
	goto u
bS:
	ir = Fn3696(m, bP, 72)
	b = m.M
	N = ir
	goto bT
bU:
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = qu
	Fn2465(m, a+8352, a+1072)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto bV
bW:
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = qQ
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = qS
	Fn1764(m, a+8352, a+976, a+960, a+944)
	b = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = qU
	goto bX
b0:
	Fn3694(m, 42, 363568)
	b = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn3694(m, 42, 371464)
	b = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = q2
	Fn3806(m, a+8352, a+848, 371168, 1711232)
	b = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = el
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = q3
	if base.I32_wrap_i64(el) != 72 {
		goto cU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = 1
	sD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	iG = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sD))))
	e1 = base.F64_convert_i32_u(iG)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = e1
	e3 = e1
cV:
	if base.F64_eq(e3, float64(0)) != 0 {
		goto az
	}
	goto b
cW:
	if base.I32_wrap_i64(aV) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(eZ) != 0 {
		goto b
	}
	goto ai
bY:
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = qZ
	Fn2465(m, a+8352, a+864)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = aV
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = q0
	eZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	if aV != 1 {
		goto cW
	}
	e0 = eZ
	goto bZ
az:
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = q8
	Fn3806(m, a+8352, a+816, 371368, 1711304)
	b = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = ac
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = em
	if ac == 0 {
		goto ay
	}
	if ac != 7 {
		goto cX
	}
	sE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	if base.I32_trunc_sat_f64_u(sE) == 0 {
		goto ay
	}
cX:
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ra
	Fn3806(m, a+8352, a+800, 371368, 1711376)
	b = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = en
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = rc
	Fn2268(m, a+6048, a+784, a+768)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = 4607182418800017408
	if base.I32_wrap_i64(ac) != 72 {
		goto cY
	}
	am = int32(*(*uint8)(unsafe.Add(b, _consts[675])))
	bR = 72
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(am<<1)+uint32(_consts[669]))))
	aM = am * 12
	an = *(*int32)(unsafe.Add(b, uint32(aM)+uint32(_consts[670])))
	iL = *(*int32)(unsafe.Add(b, uint32(aM)+uint32(_consts[671])))
	if uint32(iL) <= uint32(an) {
		goto cZ
	}
	*(*int32)(unsafe.Add(b, uint32(aM)+uint32(_consts[670]))) = an + bS
	iM = *(*int32)(unsafe.Add(b, _consts[672]))
	*(*uint8)(unsafe.Add(b, uint32(iM+int32(uint32(an)>>4)))) = uint8(bR)
	ao = an
c0:
	aN = d + ao
	*(*int64)(unsafe.Add(b, uint32(aN)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(aN)+4)) = ao + 16
	*(*int32)(unsafe.Add(b, uint32(aN))) = 0
	bT = 72
	bU = int32(*(*uint16)(unsafe.Add(b, uint32(am<<1)+uint32(_consts[669]))))
	aO = am * 12
	ap = *(*int32)(unsafe.Add(b, uint32(aO)+uint32(_consts[670])))
	iO = *(*int32)(unsafe.Add(b, uint32(aO)+uint32(_consts[671])))
	if uint32(iO) <= uint32(ap) {
		goto c1
	}
	*(*int32)(unsafe.Add(b, uint32(aO)+uint32(_consts[670]))) = ap + bU
	iP = *(*int32)(unsafe.Add(b, _consts[672]))
	*(*uint8)(unsafe.Add(b, uint32(iP+int32(uint32(ap)>>4)))) = uint8(bT)
	O = ap
c2:
	aq = d + O
	*(*int64)(unsafe.Add(b, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(aq)+4)) = O + 16
	bV = 0
	*(*int32)(unsafe.Add(b, uint32(aq))) = bV
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = rd
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = re
	Fn3768(m, O, bV, a+672)
	b = m.M
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = rg
	Fn3768(m, O, 1, a+656)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(aq))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[388]))) = base.F64_convert_i32_u(ao)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = base.F64_convert_i32_u(O)
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ay
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ri
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = rl
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = rm
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = rn
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ay
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ro
	Fn1935(m, a+8352, a+640, a+624, a+608, a+592, a+576)
	b = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = rp
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = rq
	goto b
c3:
	if base.I32_wrap_i64(aW) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(e2) != 0 {
		goto b
	}
	goto az
cU:
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q5
	Fn2465(m, a+8352, a+832)
	b = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = aW
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = q6
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	if aW != 1 {
		goto c3
	}
	e3 = e2
	goto cV
cY:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ep
	Fn3806(m, a+8352, a+752, 495608, 1720312)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	sF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = sF
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = er
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = rr
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = rs
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = rw
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = rx
	Fn2469(m, a+8352, a+736, a+720, a+704, a+688)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = ry
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = rz
	goto b
cZ:
	iN = Fn3696(m, bS, bR)
	b = m.M
	ao = iN
	goto c0
c1:
	iQ = Fn3696(m, bU, bT)
	b = m.M
	O = iQ
	goto c2
b1:
	eu = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eu
	*(*int64)(unsafe.Add(b, uint32(l0))) = eu
	goto b2
}
func Fn3648(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
