package p13

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p12"
	"unsafe"
)

func Fn80(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s int64
	var c, d float64
	e = m.G0
	b = e - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+48)) < 131073 {
		goto a
	}
	Fn936(m, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn2647(m, l0, b+32, 68560, 1400912)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	i = Fn2628(m, b+16, 68576, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(i)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	j = Fn2628(m, b, 68592, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(j)
c:
	m.G0 = b + 2096
	return
b:
	return
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var rI, b, rJ, rK, aS, c, rL, ex, ey, ez, eA, rM, eB, eC, eD, rN int32
	var rO, rP, eE, eF, eG, rQ, eH, eI, eJ, rR, rS, rT, rU, eK, eL, eM int32
	var b8, a1, rV, rW, rX, aT, a2, eN, rY, eO, rZ, b9, eP, eQ, r0, r1 int32
	var eR, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, eS, eT int32
	var eU, sf, eV, eW, eX, sg, sh, eY, eZ, e0, e1, e2, ca, cb, si, sj int32
	var sk, sl, sm, sn, so, sp, e3, e4, e5, sq, sr, cc, ss, st, su, sv int32
	var sw, e6, e7, e8, sx, e9, fa, fb, sy, sz, fc, fd, sA, fe, ff, fg int32
	var sB, sC, sD, sE, sF, a3, sG, fh, sH, fi, fj, sI, sJ, fk, fl, sK int32
	var fm, sL, fn, fo, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, aU, aV int32
	var aw, sW, sX, aW, aA, sY, N, fp, fq, sZ, a4, aX, aB, s0, O, fr int32
	var fs, s1, a5, ft, fu, fv, cd, a6, s2, s3, s4, aY, a7, fw, s5, fx int32
	var s6, ce, fy, fz, s7, s8, fA, s9, ta, tb, fB, fC, fD, cf, a8, tc int32
	var td, te, aZ, a9, fE, tf, fF, tg, cg, fG, fH, th, ti, fI, tj, tk int32
	var tl, tm, fJ, fK, fL, tn, fM, fN, ch, fO, to, ci, tp, tq, tr, fP int32
	var ts, fQ, fR, tt, tu, tv, fS, fT, fU, tw, fV, tx, ty, fW, tz, fX int32
	var cj, fY, tA, ck, tB, tC, tD, tE, tF, ba, tG, fZ, tH, cl, f0, f1 int32
	var bb, tI, f2, tJ, cm, f3, f4, bc, tK, f5, tL, cn, f6, f7, bd, tM int32
	var f8, tN, co, f9, ga, be, tO, gb, tP, cp, gc, gd, bf, tQ, ge, tR int32
	var cq, gf, gg, bg, tS, gh, tT, cr, gi, gj, bh, tU, gk, tV, cs, gl int32
	var gm, bi, tW, gn, tX, ct, gp, gq, bj, tY, gr, tZ, cu, gs, gt, bk int32
	var t0, gu, t1, cv, gv, gw, bl, t2, gx, t3, cw, gy, gz, bm, t4, gA int32
	var t5, cx, gB, gC, bn, t6, gD, t7, cy, gE, gF, bo, t8, gG, t9, cz int32
	var gH, gI, ua, ub, bp, uc, gJ, ud, cA, gK, gL, bq, ue, gM, uf, cB int32
	var gN, gO, br, ug, gP, uh, cC, gQ, gR, bs, ui, gS, uj, cD, gT, gU int32
	var bt, uk, gV, ul, cE, gW, gX, bu, um, gY, un, cF, gZ, g0, bv, uo int32
	var g1, up, cG, g2, g3, bw, uq, g4, ur, cH, g5, g6, bx, us, g7, ut int32
	var cI, g8, g9, by, uu, ha, uv, cJ, hb, hc, bz, uw, hd, ux, cK, he int32
	var hf, bA, uy, hg, uz, cL, hh, hi, bB, uA, hj, uB, cM, hk, hl, bC int32
	var uC, hm, uD, cN, hn, ho, bD, uE, hp, uF, cO, hq, hr, uG, hs, ht int32
	var hu, hv, hw, hx, hy, uH, hz, uI, cP, hA, hB, uJ, hC, uK, cQ, hD int32
	var hE, uL, hF, uM, cR, hG, hH, uN, hI, uO, cS, hJ, hK, uP, hL, uQ int32
	var cT, hM, hN, uR, hO, uS, cU, hP, hQ, uT, hR, uU, cV, hS, hT, uV int32
	var hU, uW, cW, hV, hW, uX, hX, uY, cX, hY, hZ, uZ, h0, u0, cY, h1 int32
	var h2, u1, h3, u2, cZ, h4, h5, u3, h6, h7, h8, c0, bE, u4, u5, u6 int32
	var f, bF, h9, u7, ia, u8, c1, ib, ic, u9, va, id, ie, vb, ig, vc int32
	var c2, ih, ii, vd, ij, ik, ve, il, vf, c3, im, in, vg, io, ip, vh int32
	var iq, vi, c4, ir, is, vj, it, iu, vk, iv, vl, c5, iw, ix, vm, iy int32
	var iz, vn, iA, vo, c6, iB, iC, vp, iD, iE, vq, iF, vr, c7, iG, iH int32
	var vs, iI, iJ, vt, iK, vu, c8, iL, iM, vv, iN, iO, vw, iP, vx, c9 int32
	var iQ, iR, vy, iS, iT, vz, iU, vA, da, iV, iW, vB, iX, iY, vC, iZ int32
	var vD, db, i0, i1, vE, i2, i3, vF, i4, vG, dc, i5, i6, vH, i7, i8 int32
	var vI, i9, vJ, dd, ja, jb, vK, jc, jd, vL, je, vM, de, jf, jg, vN int32
	var jh, vO, vP, vQ, vR, vS, df, vT, vU, dg, vV, vW, vX int32
	var d, ji, vY, vZ, jj, v0, v1, v2, v3, v4, dh, v5, v6, v7, v8, v9 int64
	var wa, wb, wc, wd, we, wf, wg, wh, di, wi, wj, wk, wl, wm, wn, wo int64
	var dj, wp, wq, wr, ws, wt, wu, wv, jk, jl, jm, jn, jo, jp, jq, bG int64
	var jr, P, js, jt, ju, ww, g, wx, wy, wz, wA, jv, jw, wB, wC, wD int64
	var wE, wF, dk, wG, wH, a0, wI, wJ, jx, jy, wK, wL, jz, wM, wN, wO int64
	var wP, jA, wQ, wR, jB, jC, wS, wT, wU, wV, wW, wX, wY, wZ, w0, jD int64
	var w1, w2, w3, dl, w4, w5, w6, w7, dm, jE, w8, w9, dn, jF, xa, xb int64
	var xc, xd, xe, xf, jG, jH, jI, jJ, bH, jK, xg, xh, xi, xj, xk, xl int64
	var jL, xm, xn, jM, xo, xp, xq, jN, xr, xs, xt, xu, xv, jO, jP, xw int64
	var xx, xy, xz, xA, jQ, xB, xC, jR, xD, xE, jS, jT, xF, xG, jU, xH int64
	var xI, xJ, xK, xL, jV, xM, xN, xO, jW, xP, xQ, xR, xS, do, jX, jY int64
	var xT, xU, jZ, j0, j1, j2, xV, xW, xX, xY, j3, xZ, x0, j4, dp, x1 int64
	var x2, x3, x4, x5, j5, x6, x7, j6, j7, j8, x8, x9, ya, yb, yc, yd int64
	var ye, yf, yg, j9, ka, kb, yh, yi, yj, yk, yl, kc, ym, yn, yo, yp int64
	var yq, yr, ys, yt, yu, yv, yw, yx, bI, yy, dq, yz, yA, dr, yB, yC int64
	var kd, ke, yD, yE, yF, yG, yH, ds, yI, yJ, kf, kg, yK, yL, yM, yN int64
	var yO, kh, ki, kj, kk, kl, km, kn, bJ, ko, Q, kp, kq, kr, yP, ks int64
	var kt, h, yQ, yR, ku, kv, kw, kx, ky, kz, kA, bK, kB, R, kC, kD int64
	var kE, yS, kF, kG, i, yT, yU, bL, yV, yW, yX, yY, kH, yZ, y0, y1 int64
	var y2, y3, kI, y4, y5, y6, y7, y8, y9, za, zb, zc, kJ, zd, ze, kK int64
	var kL, kM, zf, zg, kN, zh, kO, bM, zi, zj, zk, zl, zm, zn, zo, zp int64
	var kP, zq, zr, zs, zt, zu, kQ, zv, zw, zx, zy, zz, zA, zB, kR, kS int64
	var kT, kU, zC, zD, zE, dt, kV, zF, zG, zH, zI, zJ, kW, zK, zL, kX int64
	var kY, zM, zN, zO, zP, zQ, zR, zS, zT, zU, bN, kZ, k0, k1, k2, k3 int64
	var k4, du, zV, zW, k5, k6, k7, k8, k9, dv, zX, zY, la, lb, lc, ld int64
	var le, dw, zZ, z0, lf, lg, lh, li, lj, dx, z1, z2, lk, ll, lm, ln int64
	var lo, dy, z3, z4, lp, lq, lr, ls, lt, dz, z5, z6, lu, lv, lw, lx int64
	var ly, dA, z7, z8, lz, lA, lB, lC, lD, dB, z9, Aa, lE, lF, lG, lH int64
	var lI, dC, Ab, Ac, lJ, lK, lL, lM, lN, dD, Ad, Ae, lO, lP, lQ, lR int64
	var lS, dE, Af, Ag, lT, lU, lV, lW, lX, dF, lY, lZ, l5, l6, l7, l8 int64
	var l9, dG, ma, mb, mc, md, me, mf, mg, dH, mh, mi, mj, mk, ml, mm int64
	var mn, dI, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au int64
	var Av, Aw, Ax, Ay, Az, bO, mo, mp, mq, mr, ms, mt, dJ, AA, AB, mu int64
	var mv, mw, mx, my, dK, AC, AD, mz, mA, mB, mC, mD, dL, AE, AF, mE int64
	var mF, mG, mH, mI, dM, AG, AH, mJ, mK, mL, mM, mN, dN, AI, AJ, mO int64
	var mP, mQ, mR, mS, dO, AK, AL, mT, mU, mV, mW, mX, dP, AM, AN, mY int64
	var mZ, m0, m1, m2, dQ, AO, AP, m3, m4, m5, m6, m7, dR, AQ, AR, m8 int64
	var m9, na, nb, nc, dS, AS, AT, nd, ne, nf, ng, nh, dT, AU, AV, ni int64
	var nj, nk, nl, nm, dU, nn, no, np, nq, nr, ns, nt, dV, nu, nv, nw int64
	var nx, ny, nz, nA, dW, nB, nC, nD, nE, nF, nG, nH, dX, AW, AX, AY int64
	var AZ, A0, A1, A2, A3, bP, A4, A5, A6, nI, nJ, nK, A7, A8, nL, bQ int64
	var nM, nN, nO, nP, nQ, dY, nR, nS, nT, nU, nV, dZ, nW, nX, nY, d0 int64
	var nZ, n0, n1, d1, n2, n3, n4, d2, n5, n6, n7, n8, n9, d3, oa, ob int64
	var oc, d4, od, oe, of, d5, og, oh, oi, d6, oj, ok, ol, d7, om, on int64
	var oo, op, oq, d8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk int64
	var Bl, Bm, Bn, Bo, Bp, or, os, ot, ou, ov, bR, ow, Bq, Br, ox, oy int64
	var oz, oA, oB, bS, oC, Bs, Bt, oD, oE, oF, oG, oH, bT, oI, Bu, Bv int64
	var oJ, oK, oL, oM, oN, bU, oO, Bw, Bx, oP, oQ, oR, oS, oT, bV, oU int64
	var By, Bz, oV, oW, oX, oY, oZ, bW, o0, BA, BB, o1, o2, o3, o4, o5 int64
	var bX, o6, BC, BD, o7, o8, o9, pa, pb, bY, pc, BE, BF, pd, pe, pf int64
	var pg, ph, bZ, pi, BG, BH, pj, pk, pl, pm, pn, b0, po, BI, BJ, pp int64
	var pq, pr, ps, pt, b1, pu, pv, pw, px, py, pz, pA, pB, b2, pC, pD int64
	var pE, pF, pG, pH, pI, pJ, b3, pK, pL, pM, pN, pO, pP, pQ, pR, b4 int64
	var pS, pT, pU, pV, BK, BL, BM, BN, BO, BP, BQ, b5, BR, BS, BT, BU int64
	var BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, aC, B5, B6, pW, B7, B8 int64
	var d9, B9, Ca, Cb, pX, b6, pY, Cc, Cd, Ce, Cf, Cg, Ch, pZ int64
	var e, p0, Ci, ax, p1, ea, p2, eb, p3, p4, p5, aD, p6, ec, p7, p8 float64
	var p9, qa, aE, qb, ed, qc, aF, qd, ee, qe, qf, qg, qh, qi, qj, o float64
	var qk, b7, ql, qm, qn, qo, Cj, aG, qp, ef, qq, aH, qr, eg, qs, aI float64
	var qt, eh, qu, aJ, qv, ei, qw, qx, Ck, qy, qz, qA, aK, qB, ej, qC float64
	var qD, ek, qE, qF, qG, aL, qH, el, qI, aM, qJ, em, qK, qL, Cl, ay float64
	var qM, en, qN, aN, qO, eo, qP, qQ, ep, qR, qS, qT, qU, Cm, Cn, Co float64
	var eq, aO, Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, p, q, aP, qV, er, qW float64
	var es, Cx, az, qX, et, qY, Cy, eu, qZ, aQ, q0, ev, q1, q2, q3, Cz float64
	var CA, CB, q4, CC, ew, q5, CD, CE, CF, q6, q7, CG, CH, CI, CJ, CK float64
	var CL, CM, S, CN, q8, T, CO, q9, U, CP, ra, V, CQ, rb, W, CR float64
	var rc, X, CS, rd, Y, CT, re, Z, CU, rf, aa, CV, rg, ab, CW, rh float64
	var ac, CX, ri, ad, CY, rj, ae, CZ, rk, af, C0, rl, ag, C1, rm, C2 float64
	var C3, C4, C5, C6, C7, C8, ah, C9, rn, ai, Da, ro, aj, Db, rp, ak float64
	var Dc, rq, al, Dd, rr, am, De, rs, an, Df, rt, ao, Dg, ru, ap, Dh float64
	var rv, aq, Di, rw, ar, Dj, rx, as, Dk, ry, at, Dl, rz, au, Dm, rA float64
	var av, Dn, rB, Do, j, k, l, n, r, s, t, u, v, w, x, Dp float64
	var Dq, Dr, Ds, Dt, Du, Dv, y, z, A, B, C, D, E, F, G, H float64
	var I, J, K, L, aR, Dw, rC, rD, rE, rF, rG, rH float64
	_, _, _ = sc, sW, sX
	rI = m.G0
	b = rI - 7328
	m.G0 = b
	if 33030144 <= uint32(b+5264) {
		goto R
	}
	rJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(rJ-(b+5264)) < 131073 {
		goto R
	}
	Fn936(m, b+5264)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
R:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	aS = *(*int32)(unsafe.Add(a, _consts[67]))
	c = aS + l1
	p0 = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ji
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = p0
	if ji == 1 {
		ax = p0
		goto dg
	}
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = vZ
	Fn1034(m, b+7312, b+3264)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	Ci = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	ax = Ci
dg:
	if base.F64_lt(base.F64_abs(ax), float64(9.223372036854776e+18)) == 0 {
		goto dh
	}
	ey = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
di:
	if ey&6 != 0 {
		goto dj
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(jj+-1) {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 2
	eb = float64(0)
	p3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ez = base.F64_gt(p3, eb) | base.F64_lt(p3, eb)
	if ez != 0 {
		goto dl
	}
	p4 = float64(1)
dm:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = p4
	if ez == 0 {
		goto j
	}
S:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dh
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v5
	if 1 < uint64(dh+-1) {
		goto dn
	}
	p9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	qa = float64(0)
	if base.F64_gt(p9, qa)|base.F64_lt(p9, qa) == 1 {
		goto T
	}
k:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = di
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = wi
	if 1 < uint64(di+-1) {
		goto do
	}
	qg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	qh = float64(0)
	if base.F64_gt(qg, qh)|base.F64_lt(qg, qh) != 1 {
		goto l
	}
U:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dj
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = wp
	if 1 < uint64(dj+-1) {
		goto dp
	}
	qi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	qj = float64(0)
	if base.F64_gt(qi, qj)|base.F64_lt(qi, qj) == 1 {
		goto V
	}
W:
	jv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = jv
	jw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = jw
	wB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = wE
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jv
	Fn88(m, b+5248, l1, b+2896, b+2880, b+2864)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
dq:
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = wF
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dk
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = wH
	qk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if dk != 1 {
		goto dr
	}
	if base.F64_eq(qk, float64(0)) != 0 {
		goto X
	}
dr:
	b7 = qk
	a0 = dk
Y:
	wI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = wJ
	Fn2647(m, b+7312, b+2848, 69816, 1160648)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jx
	Fn2647(m, b+5232, b+2832, 87848, 1160720)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = wL
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if 1 < uint64(jz+-1) {
		goto ds
	}
	ql = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	qm = float64(0)
	if base.F64_gt(ql, qm)|base.F64_lt(ql, qm) == 1 {
		goto Z
	}
e:
	sc = base.B2i32(a0 != 1)
	if a0 != 1 {
		goto aa
	}
	if base.F64_ne(b7, float64(2)) != 0 {
		goto aa
	}
	wX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = w0
	Fn2647(m, b+7312, b+2720, 94112, 1160792)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = jD
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = w1
	if jD == 1 {
		eS = b + 5248
		goto dt
	}
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = w3
	Fn1034(m, b+7312, b+2704)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	eS = b + 7312
dt:
	aG = *(*float64)(unsafe.Add(a, uint32(eS)))
	if base.F64_lt(base.F64_abs(aG), float64(9.223372036854776e+18)) == 0 {
		goto du
	}
	eU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
dv:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if dl == 1 {
		eV = b + 5152
		goto dw
	}
	w4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = w5
	Fn1034(m, b+4576, b+2688)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	eV = b + 4576
dw:
	aH = *(*float64)(unsafe.Add(a, uint32(eV)))
	if base.F64_lt(base.F64_abs(aH), float64(9.223372036854776e+18)) == 0 {
		goto dx
	}
	eX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
dy:
	if eX&eU == 0 {
		goto dz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 0
f:
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yy
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dq
	yz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yA
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if dq != 1 {
		goto dA
	}
	if base.F64_eq(aO, float64(0)) != 0 {
		goto g
	}
	if base.F64_eq(aO, float64(1)) != 0 {
		goto g
	}
	if base.F64_eq(aO, float64(4)) != 0 {
		goto ab
	}
	if base.F64_eq(aO, float64(6)) != 0 {
		goto h
	}
	if base.F64_ne(aO, float64(2)) != 0 {
		goto m
	}
dB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	tq = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(tq)
	*(*int64)(unsafe.Add(a, uint32(c)+2104)) = 0
	tr = 0
	fP = *(*int32)(unsafe.Add(a, _consts[72]))
	if fP == tr {
		goto c
	}
	if uint32(l1) < uint32(fP) {
		goto dC
	}
	ts = *(*int32)(unsafe.Add(a, _consts[73]))
	fQ = int32(uint32(l1) >> 5)
	fR = ts + fQ&134217472 + fQ&224
	zb = *(*int64)(unsafe.Add(a, uint32(fR)))
	zc = *(*int64)(unsafe.Add(a, uint32(fR)+16))
	if zb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(zc^-1) == 0 {
		goto c
	}
dC:
	tt = *(*int32)(unsafe.Add(a, _consts[74]))
	tu = 1
	*(*uint8)(unsafe.Add(a, uint32(tt+int32(uint32(l1)>>9)))) = uint8(tu)
c:
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kJ == 1 {
		fS = l3
		goto dD
	}
	zd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ze
	Fn1034(m, b+7312, b+1456)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	fS = b + 7312
dD:
	aQ = *(*float64)(unsafe.Add(a, uint32(fS)))
	if base.F64_lt(base.F64_abs(aQ), float64(9.223372036854776e+18)) == 0 {
		goto dE
	}
	fU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
dF:
	if kJ != 1 {
		goto n
	}
	q2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(q2, base.F64_convert_i32_u(fU&62914560)) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	kK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kK
	q3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q3
	if kK != 1 {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(q3, float64(300))
	fV = 1
dH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	kO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2336)))
	Cz = *(*float64)(unsafe.Add(a, uint32(c)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kO
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bM
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = zi
	Fn1726(m, b+7312, b+1408, b+1392)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zk
	if fV != 0 {
		fW = b + 5216
		goto dI
	}
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = zm
	Fn1034(m, b+7312, b+1376)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	fW = b + 7312
dI:
	CA = *(*float64)(unsafe.Add(a, uint32(fW)))
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if zn == 1 {
		fX = b + 5072
		goto dJ
	}
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = zp
	Fn1034(m, b+4576, b+1360)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	fX = b + 4576
dJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	CB = *(*float64)(unsafe.Add(a, uint32(fX)))
	q4 = base.F64_sub(CA, CB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q4
	if base.F64_gt(q4, float64(10)) == 0 {
		goto n
	}
	kP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	zq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = zr
	zs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kP
	CC = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	ew = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.I64_extend_i32_u(cj) & 255
	fY = 1
	if uint32(fY) < uint32((cj+-1)&255) {
		goto dK
	}
	q5 = float64(0)
	ck = base.F64_gt(ew, q5) | base.F64_lt(ew, q5) ^ 1
ac:
	kQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(ck)
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	zy = *(*int64)(unsafe.Add(a, uint32(l3)))
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = zB
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = zy
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = zx
	Fn153(m, b+7312, l1, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	kR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = kR
	kS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = kS
	kT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = kT
	kU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kU
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = zD
	Fn444(m, b+3968, l1, b+1264, b+1248, b+1232)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	zE = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if zE != 1 {
		goto b
	}
	CD = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	if base.F64_ne(CD, float64(0)) != 0 {
		goto b
	}
	dt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	tD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = uint8(tD)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = q2
	kV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	zF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kV
	CE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	CF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = CF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dt
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = zH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	if kV != 6 {
		goto dL
	}
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = zJ
	Fn1540(m, b+3920, b+912)
	a = m.M
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	if 1 < uint64(kW+-1) {
		goto dM
	}
	q6 = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	q7 = float64(0)
	if base.F64_gt(q6, q7)|base.F64_lt(q6, q7) == 1 {
		goto ad
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e
	Bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Bg
	Bh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Bh
	Dp = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Dp
	Bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	Dq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Bi
	Dr = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	Bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Bj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Dr
	Ds = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	Bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Bk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Ds
	Dt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	Bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Bl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Dt
	Du = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	Bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Du
	Dv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	Bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Bn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Dv
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	h7 = 72
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(h6<<1)+uint32(_consts[91]))))
	c0 = h6 * 12
	bE = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	u4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[93])))
	if uint32(u4) <= uint32(bE) {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92]))) = bE + h8
	u5 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(u5+int32(uint32(bE)>>4)))) = uint8(h7)
	f = bE
dO:
	bF = aS + f
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Bp
	h9 = b + 576
	y = *(*float64)(unsafe.Add(a, uint32(h9)))
	or = *(*int64)(unsafe.Add(a, uint32(h9)+8))
	os = or + -1
	if 3 < uint64(os) {
		goto o
	}
	switch base.I32_wrap_i64(os) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto dP
	}
	ot = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(ot) {
		goto dQ
	}
	ou = ot
dR:
	bR = ou
af:
	u9 = 0
	va = *(*int32)(unsafe.Add(a, _consts[67]))
	id = va + f
	*(*int32)(unsafe.Add(a, uint32(id))) = 1
	if bR == 0 {
		goto dS
	}
	ow = bR
dT:
	*(*int64)(unsafe.Add(a, uint32(id+u9)+16)) = ow
	Bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Br
	ie = b + 560
	z = *(*float64)(unsafe.Add(a, uint32(ie)))
	ox = *(*int64)(unsafe.Add(a, uint32(ie)+8))
	oy = ox + -1
	if 3 < uint64(oy) {
		goto p
	}
	switch base.I32_wrap_i64(oy) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto dU
	}
	oz = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(oz) {
		goto dV
	}
	oA = oz
dW:
	bS = oA
ag:
	vd = *(*int32)(unsafe.Add(a, _consts[67]))
	ij = vd + f
	*(*int32)(unsafe.Add(a, uint32(ij))) = 2
	if bS == 0 {
		goto dX
	}
	oC = bS
dY:
	*(*int64)(unsafe.Add(a, uint32(ij+8)+16)) = oC
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Bt
	ik = b + 544
	A = *(*float64)(unsafe.Add(a, uint32(ik)))
	oD = *(*int64)(unsafe.Add(a, uint32(ik)+8))
	oE = oD + -1
	if 3 < uint64(oE) {
		goto q
	}
	switch base.I32_wrap_i64(oE) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto dZ
	}
	oF = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(oF) {
		goto d0
	}
	oG = oF
d1:
	bT = oG
ah:
	vg = *(*int32)(unsafe.Add(a, _consts[67]))
	io = vg + f
	*(*int32)(unsafe.Add(a, uint32(io))) = 3
	if bT == 0 {
		goto d2
	}
	oI = bT
d3:
	*(*int64)(unsafe.Add(a, uint32(io+16)+16)) = oI
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Bu
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Bv
	ip = b + 528
	B = *(*float64)(unsafe.Add(a, uint32(ip)))
	oJ = *(*int64)(unsafe.Add(a, uint32(ip)+8))
	oK = oJ + -1
	if 3 < uint64(oK) {
		goto r
	}
	switch base.I32_wrap_i64(oK) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto d4
	}
	oL = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(oL) {
		goto d5
	}
	oM = oL
d6:
	bU = oM
ai:
	vj = *(*int32)(unsafe.Add(a, _consts[67]))
	it = vj + f
	*(*int32)(unsafe.Add(a, uint32(it))) = 4
	if bU == 0 {
		goto d7
	}
	oO = bU
d8:
	*(*int64)(unsafe.Add(a, uint32(it+24)+16)) = oO
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Bx
	iu = b + 512
	C = *(*float64)(unsafe.Add(a, uint32(iu)))
	oP = *(*int64)(unsafe.Add(a, uint32(iu)+8))
	oQ = oP + -1
	if 3 < uint64(oQ) {
		goto s
	}
	switch base.I32_wrap_i64(oQ) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto d9
	}
	oR = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(oR) {
		goto ea
	}
	oS = oR
eb:
	bV = oS
aj:
	vm = *(*int32)(unsafe.Add(a, _consts[67]))
	iy = vm + f
	*(*int32)(unsafe.Add(a, uint32(iy))) = 5
	if bV == 0 {
		goto ec
	}
	oU = bV
ed:
	*(*int64)(unsafe.Add(a, uint32(iy+32)+16)) = oU
	By = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Bz
	iz = b + 496
	D = *(*float64)(unsafe.Add(a, uint32(iz)))
	oV = *(*int64)(unsafe.Add(a, uint32(iz)+8))
	oW = oV + -1
	if 3 < uint64(oW) {
		goto t
	}
	switch base.I32_wrap_i64(oW) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto ee
	}
	oX = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(oX) {
		goto ef
	}
	oY = oX
eg:
	bW = oY
ak:
	vp = *(*int32)(unsafe.Add(a, _consts[67]))
	iD = vp + f
	*(*int32)(unsafe.Add(a, uint32(iD))) = 6
	if bW == 0 {
		goto eh
	}
	o0 = bW
ei:
	*(*int64)(unsafe.Add(a, uint32(iD+40)+16)) = o0
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = BB
	iE = b + 480
	E = *(*float64)(unsafe.Add(a, uint32(iE)))
	o1 = *(*int64)(unsafe.Add(a, uint32(iE)+8))
	o2 = o1 + -1
	if 3 < uint64(o2) {
		goto u
	}
	switch base.I32_wrap_i64(o2) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto ej
	}
	o3 = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(o3) {
		goto ek
	}
	o4 = o3
el:
	bX = o4
al:
	vs = *(*int32)(unsafe.Add(a, _consts[67]))
	iI = vs + f
	*(*int32)(unsafe.Add(a, uint32(iI))) = 7
	if bX == 0 {
		goto em
	}
	o6 = bX
en:
	*(*int64)(unsafe.Add(a, uint32(iI+48)+16)) = o6
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = BC
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = BD
	iJ = b + 464
	F = *(*float64)(unsafe.Add(a, uint32(iJ)))
	o7 = *(*int64)(unsafe.Add(a, uint32(iJ)+8))
	o8 = o7 + -1
	if 3 < uint64(o8) {
		goto v
	}
	switch base.I32_wrap_i64(o8) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto eo
	}
	o9 = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(o9) {
		goto ep
	}
	pa = o9
eq:
	bY = pa
am:
	vv = *(*int32)(unsafe.Add(a, _consts[67]))
	iN = vv + f
	*(*int32)(unsafe.Add(a, uint32(iN))) = 8
	if bY == 0 {
		goto er
	}
	pc = bY
es:
	*(*int64)(unsafe.Add(a, uint32(iN+56)+16)) = pc
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = BF
	iO = b + 448
	G = *(*float64)(unsafe.Add(a, uint32(iO)))
	pd = *(*int64)(unsafe.Add(a, uint32(iO)+8))
	pe = pd + -1
	if 3 < uint64(pe) {
		goto w
	}
	switch base.I32_wrap_i64(pe) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto et
	}
	pf = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(pf) {
		goto eu
	}
	pg = pf
ev:
	bZ = pg
an:
	vy = *(*int32)(unsafe.Add(a, _consts[67]))
	iS = vy + f
	*(*int32)(unsafe.Add(a, uint32(iS))) = 9
	if bZ == 0 {
		goto ew
	}
	pi = bZ
ex:
	*(*int64)(unsafe.Add(a, uint32(iS+64)+16)) = pi
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = BH
	iT = b + 432
	H = *(*float64)(unsafe.Add(a, uint32(iT)))
	pj = *(*int64)(unsafe.Add(a, uint32(iT)+8))
	pk = pj + -1
	if 3 < uint64(pk) {
		goto x
	}
	switch base.I32_wrap_i64(pk) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto ey
	}
	pl = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(pl) {
		goto ez
	}
	pm = pl
eA:
	b0 = pm
ao:
	vB = *(*int32)(unsafe.Add(a, _consts[67]))
	iX = vB + f
	*(*int32)(unsafe.Add(a, uint32(iX))) = 10
	if b0 == 0 {
		goto eB
	}
	po = b0
eC:
	*(*int64)(unsafe.Add(a, uint32(iX+72)+16)) = po
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = BJ
	iY = b + 416
	I = *(*float64)(unsafe.Add(a, uint32(iY)))
	pp = *(*int64)(unsafe.Add(a, uint32(iY)+8))
	pq = pp + -1
	if 3 < uint64(pq) {
		goto y
	}
	switch base.I32_wrap_i64(pq) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto eD
	}
	pr = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(pr) {
		goto eE
	}
	ps = pr
eF:
	b1 = ps
ap:
	vE = *(*int32)(unsafe.Add(a, _consts[67]))
	i2 = vE + f
	*(*int32)(unsafe.Add(a, uint32(i2))) = 11
	if b1 == 0 {
		goto eG
	}
	pu = b1
eH:
	*(*int64)(unsafe.Add(a, uint32(i2+80)+16)) = pu
	pv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = pv
	pw = 4681205939628408832
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pv
	i3 = b + 400
	J = *(*float64)(unsafe.Add(a, uint32(i3)))
	px = *(*int64)(unsafe.Add(a, uint32(i3)+8))
	py = px + -1
	if 3 < uint64(py) {
		goto z
	}
	switch base.I32_wrap_i64(py) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto eI
	}
	pz = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(pz) {
		goto eJ
	}
	pA = pz
eK:
	b2 = pA
aq:
	vH = *(*int32)(unsafe.Add(a, _consts[67]))
	i7 = vH + f
	*(*int32)(unsafe.Add(a, uint32(i7))) = 12
	if b2 == 0 {
		goto eL
	}
	pC = b2
eM:
	*(*int64)(unsafe.Add(a, uint32(i7+88)+16)) = pC
	pD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = pD
	pE = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pD
	i8 = b + 384
	K = *(*float64)(unsafe.Add(a, uint32(i8)))
	pF = *(*int64)(unsafe.Add(a, uint32(i8)+8))
	pG = pF + -1
	if 3 < uint64(pG) {
		goto A
	}
	switch base.I32_wrap_i64(pG) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto eN
	}
	pH = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(pH) {
		goto eO
	}
	pI = pH
eP:
	b3 = pI
ar:
	vK = *(*int32)(unsafe.Add(a, _consts[67]))
	jc = vK + f
	*(*int32)(unsafe.Add(a, uint32(jc))) = 13
	if b3 == 0 {
		goto eQ
	}
	pK = b3
eR:
	*(*int64)(unsafe.Add(a, uint32(jc+96)+16)) = pK
	pL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = pL
	pM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pL
	jd = b + 368
	L = *(*float64)(unsafe.Add(a, uint32(jd)))
	pN = *(*int64)(unsafe.Add(a, uint32(jd)+8))
	pO = pN + -1
	if 3 < uint64(pO) {
		goto B
	}
	switch base.I32_wrap_i64(pO) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto eS
	}
	pP = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(pP) {
		goto eT
	}
	pQ = pP
eU:
	b4 = pQ
as:
	vN = *(*int32)(unsafe.Add(a, _consts[67]))
	jh = vN + f
	*(*int32)(unsafe.Add(a, uint32(jh))) = 14
	if b4 == 0 {
		goto eV
	}
	pS = b4
eW:
	*(*int64)(unsafe.Add(a, uint32(jh+104)+16)) = pS
	*(*int32)(unsafe.Add(a, uint32(bF))) = 14
	pT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = pT
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = base.F64_convert_i32_u(f)
	pU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = pU
	pV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = pV
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = BL
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = pT
	BM = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = BM
	Fn1171(m, b+7312, b+352, b+336, b+320)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = BO
eX:
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = BP
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = BQ
eY:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = b5
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = BR
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = BS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b5
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = BW
	Fn1722(m, b+7312, b+304, b+288, b+272, b+256)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = BY
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if vQ == 0 {
		goto eZ
	}
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B2
	Fn1564(m, b+7312, b+240, 90568, b+224, 1161512, 1)
	a = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = B4
b:
	Cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ch
	Fn752(m, b+7312, l1, b+160)
	a = m.M
	vX = m.ExcPending
	if vX == 0 {
		pZ = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pZ
		*(*int64)(unsafe.Add(a, uint32(l0))) = pZ
		m.G0 = b + 7328
		return
	}
a:
	return
dh:
	if 9218868437227405311 < base.I64_reinterpret_f64(ax)&9223372036854775807 {
		ex = 0
		goto e0
	}
	p1 = float64(4.294967296e+09)
	ea = base.F64_copysign(base.F64_sub(ax, base.F64_mul(base.F64_trunc(base.F64_mul(ax, float64(2.3283064365386963e-10))), p1)), ax)
	if base.F64_lt(ea, float64(0)) != 0 {
		goto e1
	}
	p2 = ea
e2:
	ex = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p2))
e0:
	ey = ex
	goto di
e1:
	p2 = base.F64_add(ea, p1)
	goto e2
dj:
	eK = 72
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL<<1)+uint32(_consts[91]))))
	b8 = eL * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92])))
	rV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[93])))
	if uint32(rV) <= uint32(a1) {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92]))) = a1 + eM
	rW = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(rW+int32(uint32(a1)>>4)))) = uint8(eK)
	aT = a1
e4:
	a2 = aS + aT
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aT + 16
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	jk = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = jk
	jl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jk
	eN = b + 3248
	o = *(*float64)(unsafe.Add(a, uint32(eN)))
	jm = *(*int64)(unsafe.Add(a, uint32(eN)+8))
	jn = jm + -1
	if 3 < uint64(jn) {
		goto C
	}
	switch base.I32_wrap_i64(jn) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto e5
	}
	jo = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(jo) {
		goto e6
	}
	jp = jo
e7:
	bG = jp
at:
	r0 = 0
	r1 = *(*int32)(unsafe.Add(a, _consts[67]))
	eR = r1 + aT
	*(*int32)(unsafe.Add(a, uint32(eR))) = 1
	if bG == 0 {
		goto e8
	}
	jr = bG
e9:
	*(*int64)(unsafe.Add(a, uint32(eR+r0)+16)) = jr
	*(*int32)(unsafe.Add(a, uint32(a2))) = 1
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = P
	js = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = js
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = P
	jt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = jt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(aT)
	ju = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ju
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ww
	Fn830(m, b+5216, b+3232, b+3216, b+3200, b+3184)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = g
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = wy
	Fn1017(m, b+4640, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = wA
	Fn2534(m, b+3104)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if v2 == 1 {
		eB = l3
		goto fa
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = v4
	Fn1034(m, b+7312, b+3072)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	eB = b + 7312
fa:
	aD = *(*float64)(unsafe.Add(a, uint32(eB)))
	if base.F64_lt(base.F64_abs(aD), float64(9.223372036854776e+18)) == 0 {
		goto fb
	}
	eD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
fc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 2
	if eD&127 != 0 {
		goto fd
	}
	p8 = float64(1)
fe:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = p8
	goto S
dk:
	if jj != 0 {
		goto ff
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 4607182418800017408
	goto j
dl:
	p4 = eb
	goto dm
ff:
	v0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = v1
	eA = Fn2522(m, b+3088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 2
	if eA != 0 {
		goto fg
	}
	p5 = float64(1)
fh:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = p5
	if eA != 0 {
		goto S
	}
	goto j
fg:
	p5 = float64(0)
	goto fh
fb:
	if 9218868437227405311 < base.I64_reinterpret_f64(aD)&9223372036854775807 {
		eC = 0
		goto fi
	}
	p6 = float64(4.294967296e+09)
	ec = base.F64_copysign(base.F64_sub(aD, base.F64_mul(base.F64_trunc(base.F64_mul(aD, float64(2.3283064365386963e-10))), p6)), aD)
	if base.F64_lt(ec, float64(0)) != 0 {
		goto fj
	}
	p7 = ec
fk:
	eC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p7))
fi:
	eD = eC
	goto fc
fj:
	p7 = base.F64_add(ec, p6)
	goto fk
fd:
	p8 = float64(0)
	goto fe
T:
	v8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = wb
	Fn2647(m, b+5184, b+3040, 90760, 1160576)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if wc == 1 {
		eE = b + 5216
		goto fl
	}
	wd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = we
	Fn1034(m, b+7312, b+3024)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	eE = b + 7312
fl:
	aE = *(*float64)(unsafe.Add(a, uint32(eE)))
	if base.F64_lt(base.F64_abs(aE), float64(9.223372036854776e+18)) == 0 {
		goto fm
	}
	eG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
fn:
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if wf == 1 {
		eH = b + 5184
		goto fo
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = wh
	Fn1034(m, b+4576, b+3008)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	eH = b + 4576
fo:
	aF = *(*float64)(unsafe.Add(a, uint32(eH)))
	if base.F64_lt(base.F64_abs(aF), float64(9.223372036854776e+18)) == 0 {
		goto fp
	}
	eJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
fq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	if eJ&eG != 0 {
		goto fr
	}
	qf = float64(1)
fs:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = qf
	goto k
dn:
	if dh == 0 {
		goto k
	}
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = v7
	rN = Fn2522(m, b+3056)
	a = m.M
	if rN == 0 {
		goto k
	}
	goto T
fm:
	if 9218868437227405311 < base.I64_reinterpret_f64(aE)&9223372036854775807 {
		eF = 0
		goto ft
	}
	qb = float64(4.294967296e+09)
	ed = base.F64_copysign(base.F64_sub(aE, base.F64_mul(base.F64_trunc(base.F64_mul(aE, float64(2.3283064365386963e-10))), qb)), aE)
	if base.F64_lt(ed, float64(0)) != 0 {
		goto fu
	}
	qc = ed
fv:
	eF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qc))
ft:
	eG = eF
	goto fn
fu:
	qc = base.F64_add(ed, qb)
	goto fv
fp:
	if 9218868437227405311 < base.I64_reinterpret_f64(aF)&9223372036854775807 {
		eI = 0
		goto fw
	}
	qd = float64(4.294967296e+09)
	ee = base.F64_copysign(base.F64_sub(aF, base.F64_mul(base.F64_trunc(base.F64_mul(aF, float64(2.3283064365386963e-10))), qd)), aF)
	if base.F64_lt(ee, float64(0)) != 0 {
		goto fx
	}
	qe = ee
fy:
	eI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qe))
fw:
	eJ = eI
	goto fq
fx:
	qe = base.F64_add(ee, qd)
	goto fy
fr:
	qf = float64(0)
	goto fs
l:
	wl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = wo
	Fn78(m, b+5216, b+2976, b+2960)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto U
do:
	if di == 0 {
		goto l
	}
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = wk
	rR = Fn2522(m, b+2992)
	a = m.M
	if rR != 0 {
		goto U
	}
	goto l
V:
	ws = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = wv
	Fn87(m, b+5248, l1, b+2928, b+2912)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	goto dq
dp:
	if dj == 0 {
		goto W
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = wr
	rT = Fn2522(m, b+2944)
	a = m.M
	if rT == 0 {
		goto W
	}
	goto V
e3:
	rX = Fn2538(m, eM, eK)
	a = m.M
	aT = rX
	goto e4
C:
	bG = jm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto at
e5:
	if base.F64_ge(o, float64(0)) == 0 {
		goto fz
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto C
	}
fz:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto au
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto au
	}
	eQ = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
fA:
	bG = base.I64_extend_i32_u(eQ) | -2212217395085312
	goto at
e6:
	jp = 9221120237041090560
	goto e7
au:
	rY = 0
	eO = Fn2516(m, rY, 4)
	a = m.M
	rZ = *(*int32)(unsafe.Add(a, _consts[67]))
	b9 = eO + rZ
	jq = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = jq
	*(*int32)(unsafe.Add(a, uint32(b9))) = base.F64_lt(o, float64(0))
	if uint64(jq) < 4294967296 {
		goto fB
	}
	eP = 2
fC:
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = eP
	eQ = eO
	goto fA
fB:
	eP = 1
	goto fC
e8:
	jr = -2243003720663040
	goto e9
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))))
	Dw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(df) & 255
	if 1 < uint32((df+-1)&255) {
		goto fD
	}
	rC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	rD = float64(0)
	if base.F64_gt(rC, rD)|base.F64_lt(rC, rD) == 1 {
		goto av
	}
D:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d9
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B9
	if 1 < uint64(d9+-1) {
		goto fE
	}
	rG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	rH = float64(0)
	if base.F64_gt(rG, rH)|base.F64_lt(rG, rH) == 1 {
		goto E
	}
	goto b
i:
	if aC != 1 {
		b7 = aR
		a0 = aC
		goto Y
	}
	if base.F64_ne(aR, float64(0)) != 0 {
		b7 = aR
		a0 = aC
		goto Y
	}
	goto X
Z:
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = wP
	Fn294(m, b+4512, l1, b+2800)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if 1 < uint64(jA+-1) {
		goto fF
	}
	qn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	qo = float64(0)
	if base.F64_gt(qn, qo)|base.F64_lt(qn, qo) == 1 {
		goto e
	}
aw:
	jB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = jB
	jC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = jC
	wS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = wV
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jB
	Fn88(m, b+5168, l1, b+2768, b+2752, b+2736)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 0
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	Cj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	aR = Cj
	aC = wW
	goto i
ds:
	if jz == 0 {
		goto e
	}
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = wN
	r8 = Fn2522(m, b+2816)
	a = m.M
	if r8 == 0 {
		goto e
	}
	goto Z
fF:
	if jA == 0 {
		goto aw
	}
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = wR
	sa = Fn2522(m, b+2784)
	a = m.M
	if sa != 0 {
		goto e
	}
	goto aw
F:
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = yx
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 0
	eq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if bI != 1 {
		aR = eq
		aC = bI
		goto i
	}
	if base.F64_ne(eq, float64(2)) != 0 {
		aR = eq
		aC = bI
		goto i
	}
	goto f
d:
	j3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = j3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = j3
	ep = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(cb)
	*(*float64)(unsafe.Add(a, uint32(c)+2104)) = qy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.I64_extend_i32_u(a3) & 255
	if uint32(cb&255) < 3 {
		goto G
	}
	sG = 0
	fh = *(*int32)(unsafe.Add(a, _consts[72]))
	if fh == sG {
		goto G
	}
	if uint32(l1) < uint32(fh) {
		goto fG
	}
	sH = *(*int32)(unsafe.Add(a, _consts[73]))
	fi = int32(uint32(l1) >> 5)
	fj = sH + fi&134217472 + fi&224
	xZ = *(*int64)(unsafe.Add(a, uint32(fj)))
	x0 = *(*int64)(unsafe.Add(a, uint32(fj)+16))
	if xZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(x0^-1) == 0 {
		goto G
	}
fG:
	sI = *(*int32)(unsafe.Add(a, _consts[74]))
	sJ = 1
	*(*uint8)(unsafe.Add(a, uint32(sI+int32(uint32(l1)>>9)))) = uint8(sJ)
G:
	if a3&255 == 7 {
		goto fH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 4607182418800017408
fI:
	j4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j4
	qS = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	if dp != 7 {
		goto ax
	}
	if base.I32_trunc_sat_f64_u(qS) != 0 {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(c)+2104)) = ep
	fl = b + 5152
	if uint32(a3&255) < 3 {
		aU = fl
		goto H
	}
	sK = 0
	fm = *(*int32)(unsafe.Add(a, _consts[72]))
	if fm == sK {
		goto ay
	}
	if uint32(l1) < uint32(fm) {
		goto fJ
	}
	sL = *(*int32)(unsafe.Add(a, _consts[73]))
	fn = int32(uint32(l1) >> 5)
	fo = sL + fn&134217472 + fn&224
	x1 = *(*int64)(unsafe.Add(a, uint32(fo)))
	x2 = *(*int64)(unsafe.Add(a, uint32(fo)+16))
	if x1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(x2^-1) == 0 {
		goto ay
	}
fJ:
	sM = *(*int32)(unsafe.Add(a, _consts[74]))
	sN = 1
	*(*uint8)(unsafe.Add(a, uint32(sM+int32(uint32(l1)>>9)))) = uint8(sN)
ay:
	aU = fl
H:
	yv = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = yw
	goto F
fK:
	Fn2536(m, 42, 67584)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	Fn2536(m, 42, 67584)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if a0 != 1 {
		goto f
	}
	if base.F64_ne(b7, float64(1)) != 0 {
		goto f
	}
	jX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = jX
	jY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = jY
	xT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = xU
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jX
	Fn89(m, b+7312, l1, b+1888, b+1872)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	jZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = jZ
	j0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = j0
	j1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = j1
	j2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = j2
	xV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = xY
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j2
	Fn153(m, b+7312, l1, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	goto b
du:
	if 9218868437227405311 < base.I64_reinterpret_f64(aG)&9223372036854775807 {
		eT = 0
		goto fM
	}
	qp = float64(4.294967296e+09)
	ef = base.F64_copysign(base.F64_sub(aG, base.F64_mul(base.F64_trunc(base.F64_mul(aG, float64(2.3283064365386963e-10))), qp)), aG)
	if base.F64_lt(ef, float64(0)) != 0 {
		goto fN
	}
	qq = ef
fO:
	eT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qq))
fM:
	eU = eT
	goto dv
fN:
	qq = base.F64_add(ef, qp)
	goto fO
dx:
	if 9218868437227405311 < base.I64_reinterpret_f64(aH)&9223372036854775807 {
		eW = 0
		goto fP
	}
	qr = float64(4.294967296e+09)
	eg = base.F64_copysign(base.F64_sub(aH, base.F64_mul(base.F64_trunc(base.F64_mul(aH, float64(2.3283064365386963e-10))), qr)), aH)
	if base.F64_lt(eg, float64(0)) != 0 {
		goto fQ
	}
	qs = eg
fR:
	eW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qs))
fP:
	eX = eW
	goto dy
fQ:
	qs = base.F64_add(eg, qr)
	goto fR
dz:
	w6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = w7
	Fn2647(m, b+7312, b+2672, 87744, 1160864)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dm
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dm
	if dm == 1 {
		eY = b + 5216
		goto fS
	}
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = w9
	Fn1034(m, b+7312, b+2656)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	eY = b + 7312
fS:
	aI = *(*float64)(unsafe.Add(a, uint32(eY)))
	if base.F64_lt(base.F64_abs(aI), float64(9.223372036854776e+18)) == 0 {
		goto fT
	}
	e0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
fU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	e1 = e0 & -536870913
	aJ = base.F64_convert_i32_s(e1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aJ
	if e1 != 0 {
		ca = b + 5136
		goto fV
	}
	if base.F64_lt(base.F64_abs(aJ), float64(9.223372036854776e+18)) != 0 {
		goto fW
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(aJ)&9223372036854775807 {
		e2 = 0
		goto fX
	}
	qv = float64(4.294967296e+09)
	ei = base.F64_copysign(base.F64_sub(aJ, base.F64_mul(base.F64_trunc(base.F64_mul(aJ, float64(2.3283064365386963e-10))), qv)), aJ)
	if base.F64_lt(ei, float64(0)) != 0 {
		goto fY
	}
	qw = ei
fZ:
	e2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qw))
fX:
	if e2&536870912 != 0 {
		qx = float64(5.36870912e+08)
		goto f0
	}
fW:
	qx = float64(0)
f0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = qx
	ca = b + 5120
fV:
	dn = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	jF = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dn
	if dn != 1 {
		goto f1
	}
	Ck = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.F64_eq(Ck, float64(0)) != 0 {
		goto f
	}
f1:
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = xb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	xc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = xd
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3392)))
	qy = *(*float64)(unsafe.Add(a, uint32(c)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.I64_extend_i32_u(cb) & 255
	xe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = xf
	Fn2647(m, b+7312, b+2640, 69816, 1160936)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jG
	Fn2647(m, b+7312, b+2624, 87960, 1161008)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jI
	Fn2647(m, b+5216, b+2608, 94096, 1161080)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bH
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bH
	if 1 < uint64(bH+-1) {
		goto f2
	}
	qz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	qA = float64(0)
	if base.F64_gt(qz, qA)|base.F64_lt(qz, qA) == 1 {
		goto az
	}
I:
	jO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = jO
	jP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = jP
	xw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = xz
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jP
	Fn88(m, b+7312, l1, b+2464, b+2448, b+2432)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = xA
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jQ
	if jQ != 1 {
		goto f3
	}
	qD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.F64_ne(qD, float64(2))&base.F64_ne(qD, float64(6)) == 0 {
		goto F
	}
f3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))))
	ek = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.I64_extend_i32_u(cc) & 255
	if 1 < uint32((cc+-1)&255) {
		goto f4
	}
	qE = float64(0)
	if base.F64_gt(ek, qE)|base.F64_lt(ek, qE) == 1 {
		goto aA
	}
	goto d
fT:
	if 9218868437227405311 < base.I64_reinterpret_f64(aI)&9223372036854775807 {
		eZ = 0
		goto f5
	}
	qt = float64(4.294967296e+09)
	eh = base.F64_copysign(base.F64_sub(aI, base.F64_mul(base.F64_trunc(base.F64_mul(aI, float64(2.3283064365386963e-10))), qt)), aI)
	if base.F64_lt(eh, float64(0)) != 0 {
		goto f6
	}
	qu = eh
f7:
	eZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qu))
f5:
	e0 = eZ
	goto fU
f6:
	qu = base.F64_add(eh, qt)
	goto f7
fY:
	qw = base.F64_add(ei, qv)
	goto fZ
az:
	xi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = xl
	Fn89(m, b+5232, l1, b+2576, b+2560)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	sn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if sn == 0 {
		goto fL
	}
	jL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = jL
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = xn
	jM = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jL
	Fn1172(m, b+5120, b+2544, b+2528, -1554927784)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if xo == 1 {
		e3 = b + 5120
		goto f8
	}
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = xq
	Fn1034(m, b+4576, b+2512)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	e3 = b + 4576
f8:
	aK = *(*float64)(unsafe.Add(a, uint32(e3)))
	if base.F64_lt(base.F64_abs(aK), float64(9.223372036854776e+18)) == 0 {
		goto f9
	}
	e5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
ga:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_s(e5 | 256)
	jN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = jN
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = xs
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jN
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = xt
	Fn1564(m, b+7312, b+2496, 32888, b+2480, 1161152, 1)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = xv
	goto I
f2:
	if bH == 0 {
		goto I
	}
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = xh
	sl = Fn2522(m, b+2592)
	a = m.M
	if sl == 0 {
		goto I
	}
	goto az
f9:
	if 9218868437227405311 < base.I64_reinterpret_f64(aK)&9223372036854775807 {
		e4 = 0
		goto gb
	}
	qB = float64(4.294967296e+09)
	ej = base.F64_copysign(base.F64_sub(aK, base.F64_mul(base.F64_trunc(base.F64_mul(aK, float64(2.3283064365386963e-10))), qB)), aK)
	if base.F64_lt(ej, float64(0)) != 0 {
		goto gc
	}
	qC = ej
gd:
	e4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qC))
gb:
	e5 = e4
	goto ga
gc:
	qC = base.F64_add(ej, qB)
	goto gd
aA:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if 1 < uint64(jR+-1) {
		goto ge
	}
	qF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	qG = float64(0)
	if base.F64_gt(qF, qG)|base.F64_lt(qF, qG) == 1 {
		goto d
	}
aB:
	su = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if su == 0 {
		goto fK
	}
	jS = 4681203740605153280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = jS
	jT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = jT
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = xG
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jT
	Fn1172(m, b+7312, b+2384, b+2368, 118560404)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = jU
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = xH
	if jU == 1 {
		e6 = b + 5120
		goto gf
	}
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = xJ
	Fn1034(m, b+4576, b+2352)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	e6 = b + 4576
gf:
	aL = *(*float64)(unsafe.Add(a, uint32(e6)))
	if base.F64_lt(base.F64_abs(aL), float64(9.223372036854776e+18)) == 0 {
		goto gg
	}
	e8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
gh:
	if dl == 1 {
		e9 = b + 5152
		goto gi
	}
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = xL
	Fn1034(m, b+4400, b+2336)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	e9 = b + 4400
gi:
	aM = *(*float64)(unsafe.Add(a, uint32(e9)))
	if base.F64_lt(base.F64_abs(aM), float64(9.223372036854776e+18)) == 0 {
		goto gj
	}
	fb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
gk:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_s(fb | e8)
	jV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = jV
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = xN
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jV
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = xO
	Fn1564(m, b+7312, b+2320, 94112, b+2304, 1161224, 1)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	jW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jW
	qL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = qL
	if jW == 1 {
		ay = qL
		goto gl
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = xQ
	Fn1034(m, b+7312, b+2288)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	Cl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	ay = Cl
gl:
	if base.F64_lt(base.F64_abs(ay), float64(9.223372036854776e+18)) == 0 {
		goto gm
	}
	fd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
gn:
	if dl == 1 {
		fe = b + 5152
		goto gp
	}
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = xS
	Fn1034(m, b+4576, b+2272)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	fe = b + 4576
gp:
	aN = *(*float64)(unsafe.Add(a, uint32(fe)))
	if base.F64_lt(base.F64_abs(aN), float64(9.223372036854776e+18)) == 0 {
		goto gq
	}
	fg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
gr:
	do = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = do
	qQ = base.F64_convert_i32_s(fg | fd)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qQ
	sB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = uint8(sB)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4616189618054758400
	aR = float64(4)
	aC = do
	goto i
f4:
	if cc&255 == 0 {
		goto d
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = xC
	ss = Fn2522(m, b+2416)
	a = m.M
	if ss == 0 {
		goto d
	}
	goto aA
ge:
	if jR == 0 {
		goto aB
	}
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = xE
	st = Fn2522(m, b+2400)
	a = m.M
	if st != 0 {
		goto d
	}
	goto aB
gg:
	if 9218868437227405311 < base.I64_reinterpret_f64(aL)&9223372036854775807 {
		e7 = 0
		goto gs
	}
	qH = float64(4.294967296e+09)
	el = base.F64_copysign(base.F64_sub(aL, base.F64_mul(base.F64_trunc(base.F64_mul(aL, float64(2.3283064365386963e-10))), qH)), aL)
	if base.F64_lt(el, float64(0)) != 0 {
		goto gt
	}
	qI = el
gu:
	e7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qI))
gs:
	e8 = e7
	goto gh
gt:
	qI = base.F64_add(el, qH)
	goto gu
gj:
	if 9218868437227405311 < base.I64_reinterpret_f64(aM)&9223372036854775807 {
		fa = 0
		goto gv
	}
	qJ = float64(4.294967296e+09)
	em = base.F64_copysign(base.F64_sub(aM, base.F64_mul(base.F64_trunc(base.F64_mul(aM, float64(2.3283064365386963e-10))), qJ)), aM)
	if base.F64_lt(em, float64(0)) != 0 {
		goto gw
	}
	qK = em
gx:
	fa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qK))
gv:
	fb = fa
	goto gk
gw:
	qK = base.F64_add(em, qJ)
	goto gx
gm:
	if 9218868437227405311 < base.I64_reinterpret_f64(ay)&9223372036854775807 {
		fc = 0
		goto gy
	}
	qM = float64(4.294967296e+09)
	en = base.F64_copysign(base.F64_sub(ay, base.F64_mul(base.F64_trunc(base.F64_mul(ay, float64(2.3283064365386963e-10))), qM)), ay)
	if base.F64_lt(en, float64(0)) != 0 {
		goto gz
	}
	qN = en
gA:
	fc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qN))
gy:
	fd = fc
	goto gn
gz:
	qN = base.F64_add(en, qM)
	goto gA
gq:
	if 9218868437227405311 < base.I64_reinterpret_f64(aN)&9223372036854775807 {
		ff = 0
		goto gB
	}
	qO = float64(4.294967296e+09)
	eo = base.F64_copysign(base.F64_sub(aN, base.F64_mul(base.F64_trunc(base.F64_mul(aN, float64(2.3283064365386963e-10))), qO)), aN)
	if base.F64_lt(eo, float64(0)) != 0 {
		goto gC
	}
	qP = eo
gD:
	ff = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qP))
gB:
	fg = ff
	goto gr
gC:
	qP = base.F64_add(eo, qO)
	goto gD
fH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 2
	fk = base.I32_trunc_sat_f64_u(ep)
	if fk != 0 {
		goto gE
	}
	qR = float64(0)
gF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = qR
	if fk == 0 {
		goto F
	}
	goto fI
gE:
	qR = float64(1)
	goto gF
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = qS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dp
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = x3
	Fn2647(m, b+5072, b+2256, 68536, 1161296)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	sP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if sP != 6 {
		goto gG
	}
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = x5
	Fn1540(m, b+4384, b+2160)
	a = m.M
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if 1 < uint64(j5+-1) {
		goto gH
	}
	qT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	qU = float64(0)
	if base.F64_gt(qT, qU)|base.F64_lt(qT, qU) == 1 {
		goto aC
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e
	kc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	Co = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = kc
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = yn
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kc
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = yq
	Fn1598(m, b+7312, b+2048, b+2032, b+2016)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ys
gI:
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = yu
	aU = b + 5056
	goto H
gG:
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = yg
	Fn2647(m, b+4992, b+2240, 7544, 1469600)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	Cn = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ka
	kb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j9
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = yi
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = kb
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = yl
	Fn1722(m, b+5056, b+2224, b+2208, b+2192, b+2176)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	aU = b + 5056
	goto H
aC:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = j6
	Fn2647(m, b+5008, b+2128, 7544, 1161368)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 37
	Cm = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Cm
	j8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = j8
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = yb
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = j8
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ye
	Fn1722(m, b+5040, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	goto gI
gH:
	if j5 == 0 {
		goto aD
	}
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = x7
	sQ = Fn2522(m, b+2144)
	a = m.M
	if sQ == 0 {
		goto aD
	}
	goto aC
h:
	kH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	yZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = y0
	y1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = y1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kH
	Cy = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Cy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	eu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.I64_extend_i32_u(ch) & 255
	fO = 1
	if uint32(fO) < uint32((ch+-1)&255) {
		goto gJ
	}
	qZ = float64(0)
	ci = base.F64_gt(eu, qZ) | base.F64_lt(eu, qZ) ^ 1
aE:
	kI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(ci)
	y4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = za
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kI
	Fn153(m, b+7312, l1, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto b
ab:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bL == 1 {
		fJ = l3
		goto gK
	}
	yV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = yW
	Fn1034(m, b+7312, b+1568)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	fJ = b + 7312
gK:
	aP = *(*float64)(unsafe.Add(a, uint32(fJ)))
	if base.F64_lt(base.F64_abs(aP), float64(9.223372036854776e+18)) == 0 {
		goto gL
	}
	fL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
gM:
	es = *(*float64)(unsafe.Add(a, uint32(l3)))
	if bL != 1 {
		goto gN
	}
	if base.F64_eq(es, base.F64_convert_i32_u(fL&4194048)) != 0 {
		goto h
	}
gN:
	if bL == 1 {
		az = es
		goto gO
	}
	yX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = yY
	Fn1034(m, b+7312, b+1552)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	Cx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	az = Cx
gO:
	if base.F64_lt(base.F64_abs(az), float64(9.223372036854776e+18)) == 0 {
		goto gP
	}
	fN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
gQ:
	if bL != 1 {
		goto c
	}
	if base.F64_ne(es, base.F64_convert_i32_u(fN&62914560)) != 0 {
		goto c
	}
	goto h
g:
	fB = 72
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(fC<<1)+uint32(_consts[91]))))
	cf = fC * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[92])))
	tc = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[93])))
	if uint32(tc) <= uint32(a8) {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[92]))) = a8 + fD
	td = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(td+int32(uint32(a8)>>4)))) = uint8(fB)
	aZ = a8
gS:
	a9 = aS + aZ
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aZ + 16
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ku = 4644776920376934400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = ku
	kv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ku
	fE = b + 144
	q = *(*float64)(unsafe.Add(a, uint32(fE)))
	kw = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	kx = kw + -1
	if 3 < uint64(kx) {
		goto J
	}
	switch base.I32_wrap_i64(kx) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto gT
	}
	ky = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ky) {
		goto gU
	}
	kz = ky
gV:
	bK = kz
aF:
	th = 0
	ti = *(*int32)(unsafe.Add(a, _consts[67]))
	fI = ti + aZ
	*(*int32)(unsafe.Add(a, uint32(fI))) = 1
	if bK == 0 {
		goto gW
	}
	kB = bK
gX:
	*(*int64)(unsafe.Add(a, uint32(fI+th)+16)) = kB
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = R
	kC = 4644776920376934400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = kC
	kD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = kD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_convert_i32_u(aZ)
	kE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kE
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yS
	Fn830(m, b+7312, b+128, b+112, b+96, b+80)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = kG
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn1017(m, b+4208, b+64, b+48, b+32, b+16)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b))) = yU
	Fn2534(m, b)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = dr
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = yC
	kd = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dr
	aW = b + 1792
	aA = b + 1776
	sY = m.G0
	N = sY - 32
	m.G0 = N
	ke = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if ke != dr {
		goto gY
	}
	yD = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	Cp = *(*float64)(unsafe.Add(a, uint32(aW)))
	Cq = *(*float64)(unsafe.Add(a, uint32(aA)))
	a4 = base.B2i32(yD == 1) & base.F64_eq(Cp, Cq)
K:
	m.G0 = N + 32
	if a4 != 0 {
		goto c
	}
	ds = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = ds
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = yJ
	kf = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ds
	aX = b + 1760
	aB = b + 1744
	s0 = m.G0
	O = s0 - 32
	m.G0 = O
	kg = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if kg != ds {
		goto gZ
	}
	yK = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	Ct = *(*float64)(unsafe.Add(a, uint32(aX)))
	Cu = *(*float64)(unsafe.Add(a, uint32(aB)))
	a5 = base.B2i32(yK == 1) & base.F64_eq(Ct, Cu)
L:
	m.G0 = O + 32
	if a5 != 0 {
		goto c
	}
	ft = 72
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(fu<<1)+uint32(_consts[91]))))
	cd = fu * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[92])))
	s2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[93])))
	if uint32(s2) <= uint32(a6) {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[92]))) = a6 + fv
	s3 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(s3+int32(uint32(a6)>>4)))) = uint8(ft)
	aY = a6
g1:
	a7 = aS + aY
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = aY + 16
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	kh = 4644495445400223744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = kh
	ki = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kh
	fw = b + 1728
	p = *(*float64)(unsafe.Add(a, uint32(fw)))
	kj = *(*int64)(unsafe.Add(a, uint32(fw)+8))
	kk = kj + -1
	if 3 < uint64(kk) {
		goto M
	}
	switch base.I32_wrap_i64(kk) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto g2
	}
	kl = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(kl) {
		goto g3
	}
	km = kl
g4:
	bJ = km
aG:
	s7 = 0
	s8 = *(*int32)(unsafe.Add(a, _consts[67]))
	fA = s8 + aY
	*(*int32)(unsafe.Add(a, uint32(fA))) = 1
	if bJ == 0 {
		goto g5
	}
	ko = bJ
g6:
	*(*int64)(unsafe.Add(a, uint32(fA+s7)+16)) = ko
	*(*int32)(unsafe.Add(a, uint32(a7))) = 1
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Q
	kp = 4644495445400223744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = kp
	kq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = kq
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(aY)
	kr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kr
	yP = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = yP
	Fn830(m, b+7312, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = kt
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	Fn1017(m, b+4064, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = yR
	Fn2534(m, b+1584)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	aV = base.I32_trunc_sat_f64_u(aO)
	aw = base.I32_wrap_i64(dq)
	sW = base.B2i32(aw != 1)
	if aw != 1 {
		goto g7
	}
	if aV == 0 {
		goto g
	}
g7:
	if aw != 1 {
		goto g8
	}
	if aV == 1 {
		goto g
	}
g8:
	sX = base.B2i32(aw != 1)
	if aw != 1 {
		goto g9
	}
	if aV == 4 {
		goto ab
	}
g9:
	if aw != 1 {
		goto ha
	}
	if aV == 6 {
		goto h
	}
ha:
	if aw != 1 {
		goto m
	}
	if aV == 2 {
		goto dB
	}
	goto m
gY:
	fp = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fq = base.I32_wrap_i64(ke)
	if fq&-129 != 67 {
		goto hb
	}
	if fp&-129 == 67 {
		yE = *(*int64)(unsafe.Add(a, uint32(aW)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = yE
		yF = *(*int64)(unsafe.Add(a, uint32(aW)))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = yF
		yG = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(N))) = yG
		yH = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = yH
		sZ = Fn2629(m, N+16, N)
		a = m.M
		a4 = sZ
		goto K
	}
hb:
	if fq != fp {
		a4 = 0
		goto K
	}
	Cr = *(*float64)(unsafe.Add(a, uint32(aW)))
	Cs = *(*float64)(unsafe.Add(a, uint32(aA)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(Cr) == base.I32_trunc_sat_f64_u(Cs))
	goto K
gZ:
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fs = base.I32_wrap_i64(kg)
	if fs&-129 != 67 {
		goto hc
	}
	if fr&-129 == 67 {
		yL = *(*int64)(unsafe.Add(a, uint32(aX)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = yL
		yM = *(*int64)(unsafe.Add(a, uint32(aX)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = yM
		yN = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(O))) = yN
		yO = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = yO
		s1 = Fn2629(m, O+16, O)
		a = m.M
		a5 = s1
		goto L
	}
hc:
	if fs != fr {
		a5 = 0
		goto L
	}
	Cv = *(*float64)(unsafe.Add(a, uint32(aX)))
	Cw = *(*float64)(unsafe.Add(a, uint32(aB)))
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(Cv) == base.I32_trunc_sat_f64_u(Cw))
	goto L
g0:
	s4 = Fn2538(m, fv, ft)
	a = m.M
	aY = s4
	goto g1
M:
	bJ = kj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto aG
g2:
	if base.F64_ge(p, float64(0)) == 0 {
		goto hd
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto M
	}
hd:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aH
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aH
	}
	fz = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
he:
	bJ = base.I64_extend_i32_u(fz) | -2212217395085312
	goto aG
g3:
	km = 9221120237041090560
	goto g4
aH:
	s5 = 0
	fx = Fn2516(m, s5, 4)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, _consts[67]))
	ce = fx + s6
	kn = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = kn
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.F64_lt(p, float64(0))
	if uint64(kn) < 4294967296 {
		goto hf
	}
	fy = 2
hg:
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = fy
	fz = fx
	goto he
hf:
	fy = 1
	goto hg
g5:
	ko = -2243003720663040
	goto g6
gR:
	te = Fn2538(m, fD, fB)
	a = m.M
	aZ = te
	goto gS
J:
	bK = kw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto aF
gT:
	if base.F64_ge(q, float64(0)) == 0 {
		goto hh
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto J
	}
hh:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aI
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aI
	}
	fH = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
hi:
	bK = base.I64_extend_i32_u(fH) | -2212217395085312
	goto aF
gU:
	kz = 9221120237041090560
	goto gV
aI:
	tf = 0
	fF = Fn2516(m, tf, 4)
	a = m.M
	tg = *(*int32)(unsafe.Add(a, _consts[67]))
	cg = fF + tg
	kA = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = kA
	*(*int32)(unsafe.Add(a, uint32(cg))) = base.F64_lt(q, float64(0))
	if uint64(kA) < 4294967296 {
		goto hj
	}
	fG = 2
hk:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = fG
	fH = fF
	goto hi
hj:
	fG = 1
	goto hk
gW:
	kB = -2243003720663040
	goto gX
gL:
	if 9218868437227405311 < base.I64_reinterpret_f64(aP)&9223372036854775807 {
		fK = 0
		goto hl
	}
	qV = float64(4.294967296e+09)
	er = base.F64_copysign(base.F64_sub(aP, base.F64_mul(base.F64_trunc(base.F64_mul(aP, float64(2.3283064365386963e-10))), qV)), aP)
	if base.F64_lt(er, float64(0)) != 0 {
		goto hm
	}
	qW = er
hn:
	fK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qW))
hl:
	fL = fK
	goto gM
hm:
	qW = base.F64_add(er, qV)
	goto hn
gP:
	if 9218868437227405311 < base.I64_reinterpret_f64(az)&9223372036854775807 {
		fM = 0
		goto ho
	}
	qX = float64(4.294967296e+09)
	et = base.F64_copysign(base.F64_sub(az, base.F64_mul(base.F64_trunc(base.F64_mul(az, float64(2.3283064365386963e-10))), qX)), az)
	if base.F64_lt(et, float64(0)) != 0 {
		goto hp
	}
	qY = et
hq:
	fM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qY))
ho:
	fN = fM
	goto gQ
hp:
	qY = base.F64_add(et, qX)
	goto hq
gJ:
	if ch&255 == 0 {
		ci = fO
		goto aE
	}
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = y3
	to = Fn2522(m, b+1536)
	a = m.M
	ci = base.B2i32(to == 0)
	goto aE
dE:
	if 9218868437227405311 < base.I64_reinterpret_f64(aQ)&9223372036854775807 {
		fT = 0
		goto hr
	}
	q0 = float64(4.294967296e+09)
	ev = base.F64_copysign(base.F64_sub(aQ, base.F64_mul(base.F64_trunc(base.F64_mul(aQ, float64(2.3283064365386963e-10))), q0)), aQ)
	if base.F64_lt(ev, float64(0)) != 0 {
		goto hs
	}
	q1 = ev
ht:
	fT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q1))
hr:
	fU = fT
	goto dF
hs:
	q1 = base.F64_add(ev, q0)
	goto ht
n:
	bP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	A4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bP
	Do = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	A5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = A6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = A4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Do
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	j = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	nI = base.I64_extend_i32_u(hs)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bP
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	nJ = base.I64_extend_i32_u(ht)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bP
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = l
	nK = base.I64_extend_i32_u(hu)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nK
	A7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = A8
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
	nL = base.I64_extend_i32_u(hv)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = nL
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	s = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bQ
	u = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	nN = nM + -1
	if 3 < uint64(nN) {
		goto N
	}
	switch base.I32_wrap_i64(nN) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto hu
	}
	nO = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(nO) {
		goto hv
	}
	nP = nO
hw:
	dY = nP
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dY
	v = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	nS = nR + -1
	if 3 < uint64(nS) {
		goto O
	}
	switch base.I32_wrap_i64(nS) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto hx
	}
	nT = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(nT) {
		goto hy
	}
	nU = nT
hz:
	dZ = nU
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dZ
	switch hs + -1 {
	case 0:
		goto hA
	default:
	case 3:
		goto hB
	}
hC:
	d0 = nI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d0
	switch ht + -1 {
	case 0:
		goto hD
	default:
	case 3:
		goto hE
	}
hF:
	d1 = nJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d1
	switch hu + -1 {
	case 0:
		goto hG
	default:
	case 3:
		goto hH
	}
hI:
	d2 = nK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = d2
	w = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	n6 = n5 + -1
	if 3 < uint64(n6) {
		goto P
	}
	switch base.I32_wrap_i64(n6) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto hJ
	}
	n7 = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(n7) {
		goto hK
	}
	n8 = n7
hL:
	d3 = n8
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = d3
	switch hv + -1 {
	case 0:
		goto hM
	default:
	case 3:
		goto hN
	}
hO:
	d4 = nL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = d4
	switch hw + -1 {
	case 0:
		goto hP
	default:
	case 3:
		goto hQ
	}
hR:
	d5 = base.I64_extend_i32_u(hw)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d5
	switch hx + -1 {
	case 0:
		goto hS
	default:
	case 3:
		goto hT
	}
hU:
	d6 = base.I64_extend_i32_u(hx)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d6
	switch hy + -1 {
	case 0:
		goto hV
	default:
	case 3:
		goto hW
	}
hX:
	d7 = base.I64_extend_i32_u(hy)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d7
	x = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	on = om + -1
	if 3 < uint64(on) {
		goto Q
	}
	switch base.I32_wrap_i64(on) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto hY
	}
	oo = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(oo) {
		goto hZ
	}
	op = oo
h0:
	d8 = op
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = d8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Be
	Fn1751(m, b+7312, b+208, b+192, b+176, 14, b+3280)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	goto b
dG:
	kL = 4643985272004935680
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = kL
	kM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = kM
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = zg
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kM
	Fn1534(m, b+7312, b+1440, b+1424)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kN
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = zh
	fV = base.B2i32(kN == 1)
	goto dH
dK:
	if cj&255 == 0 {
		ck = fY
		goto ac
	}
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = zu
	tA = Fn2522(m, b+1344)
	a = m.M
	ck = base.B2i32(tA == 0)
	goto ac
dL:
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Aq
	Fn2647(m, b+7312, b+1216, 69360, 1469672)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = As
	At = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = At
	C2 = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = C2
	Au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Au
	C3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = C3
	Av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Av
	C4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = C4
	C5 = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	Aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = Aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = C5
	C6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	Ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Ax
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = C6
	C7 = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	Ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = C7
	C8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	Az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = Az
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = C8
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bO
	mo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = bO
	bp = b + 1200
	mp = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	mq = mp + -1
	if 3 < uint64(mq) {
		goto aU
	}
	switch base.I32_wrap_i64(mq) {
	default:
	case 1, 2:
		goto aU
	case 3:
		goto h1
	}
	mr = *(*int64)(unsafe.Add(a, uint32(bp)))
	if 18444492273895866367 < uint64(mr) {
		goto h2
	}
	ms = mr
h3:
	dJ = ms
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dJ
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = AB
	bq = b + 1184
	mu = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	mv = mu + -1
	if 3 < uint64(mv) {
		goto aW
	}
	switch base.I32_wrap_i64(mv) {
	default:
	case 1, 2:
		goto aW
	case 3:
		goto h4
	}
	mw = *(*int64)(unsafe.Add(a, uint32(bq)))
	if 18444492273895866367 < uint64(mw) {
		goto h5
	}
	mx = mw
h6:
	dK = mx
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = dK
	AC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = AD
	br = b + 1168
	mz = *(*int64)(unsafe.Add(a, uint32(br)+8))
	mA = mz + -1
	if 3 < uint64(mA) {
		goto aY
	}
	switch base.I32_wrap_i64(mA) {
	default:
	case 1, 2:
		goto aY
	case 3:
		goto h7
	}
	mB = *(*int64)(unsafe.Add(a, uint32(br)))
	if 18444492273895866367 < uint64(mB) {
		goto h8
	}
	mC = mB
h9:
	dL = mC
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = dL
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = AF
	bs = b + 1152
	mE = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	mF = mE + -1
	if 3 < uint64(mF) {
		goto a0
	}
	switch base.I32_wrap_i64(mF) {
	default:
	case 1, 2:
		goto a0
	case 3:
		goto ia
	}
	mG = *(*int64)(unsafe.Add(a, uint32(bs)))
	if 18444492273895866367 < uint64(mG) {
		goto ib
	}
	mH = mG
ic:
	dM = mH
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dM
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = AH
	bt = b + 1136
	mJ = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	mK = mJ + -1
	if 3 < uint64(mK) {
		goto a2
	}
	switch base.I32_wrap_i64(mK) {
	default:
	case 1, 2:
		goto a2
	case 3:
		goto id
	}
	mL = *(*int64)(unsafe.Add(a, uint32(bt)))
	if 18444492273895866367 < uint64(mL) {
		goto ie
	}
	mM = mL
ig:
	dN = mM
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = dN
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = AJ
	bu = b + 1120
	mO = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	mP = mO + -1
	if 3 < uint64(mP) {
		goto a4
	}
	switch base.I32_wrap_i64(mP) {
	default:
	case 1, 2:
		goto a4
	case 3:
		goto ih
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(bu)))
	if 18444492273895866367 < uint64(mQ) {
		goto ii
	}
	mR = mQ
ij:
	dO = mR
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dO
	AK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = AL
	bv = b + 1104
	mT = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	mU = mT + -1
	if 3 < uint64(mU) {
		goto a6
	}
	switch base.I32_wrap_i64(mU) {
	default:
	case 1, 2:
		goto a6
	case 3:
		goto ik
	}
	mV = *(*int64)(unsafe.Add(a, uint32(bv)))
	if 18444492273895866367 < uint64(mV) {
		goto il
	}
	mW = mV
im:
	dP = mW
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dP
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = AN
	bw = b + 1088
	mY = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	mZ = mY + -1
	if 3 < uint64(mZ) {
		goto a8
	}
	switch base.I32_wrap_i64(mZ) {
	default:
	case 1, 2:
		goto a8
	case 3:
		goto in
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(bw)))
	if 18444492273895866367 < uint64(m0) {
		goto io
	}
	m1 = m0
ip:
	dQ = m1
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dQ
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = AP
	bx = b + 1072
	m3 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	m4 = m3 + -1
	if 3 < uint64(m4) {
		goto ba
	}
	switch base.I32_wrap_i64(m4) {
	default:
	case 1, 2:
		goto ba
	case 3:
		goto iq
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(bx)))
	if 18444492273895866367 < uint64(m5) {
		goto ir
	}
	m6 = m5
is:
	dR = m6
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dR
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = AR
	by = b + 1056
	m8 = *(*int64)(unsafe.Add(a, uint32(by)+8))
	m9 = m8 + -1
	if 3 < uint64(m9) {
		goto bc
	}
	switch base.I32_wrap_i64(m9) {
	default:
	case 1, 2:
		goto bc
	case 3:
		goto it
	}
	na = *(*int64)(unsafe.Add(a, uint32(by)))
	if 18444492273895866367 < uint64(na) {
		goto iu
	}
	nb = na
iv:
	dS = nb
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dS
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = AT
	bz = b + 1040
	nd = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	ne = nd + -1
	if 3 < uint64(ne) {
		goto be
	}
	switch base.I32_wrap_i64(ne) {
	default:
	case 1, 2:
		goto be
	case 3:
		goto iw
	}
	nf = *(*int64)(unsafe.Add(a, uint32(bz)))
	if 18444492273895866367 < uint64(nf) {
		goto ix
	}
	ng = nf
iy:
	dT = ng
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = AV
	bA = b + 1024
	ni = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	nj = ni + -1
	if 3 < uint64(nj) {
		goto bg
	}
	switch base.I32_wrap_i64(nj) {
	default:
	case 1, 2:
		goto bg
	case 3:
		goto iz
	}
	nk = *(*int64)(unsafe.Add(a, uint32(bA)))
	if 18444492273895866367 < uint64(nk) {
		goto iA
	}
	nl = nk
iB:
	dU = nl
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dU
	nn = 4681205939628408832
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = nn
	no = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = no
	bB = b + 1008
	np = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	nq = np + -1
	if 3 < uint64(nq) {
		goto bi
	}
	switch base.I32_wrap_i64(nq) {
	default:
	case 1, 2:
		goto bi
	case 3:
		goto iC
	}
	nr = *(*int64)(unsafe.Add(a, uint32(bB)))
	if 18444492273895866367 < uint64(nr) {
		goto iD
	}
	ns = nr
iE:
	dV = ns
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dV
	nu = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = nu
	nv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = nv
	bC = b + 992
	nw = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	nx = nw + -1
	if 3 < uint64(nx) {
		goto bk
	}
	switch base.I32_wrap_i64(nx) {
	default:
	case 1, 2:
		goto bk
	case 3:
		goto iF
	}
	ny = *(*int64)(unsafe.Add(a, uint32(bC)))
	if 18444492273895866367 < uint64(ny) {
		goto iG
	}
	nz = ny
iH:
	dW = nz
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dW
	nB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = nB
	nC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = nC
	bD = b + 976
	nD = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	nE = nD + -1
	if 3 < uint64(nE) {
		goto bm
	}
	switch base.I32_wrap_i64(nE) {
	default:
	case 1, 2:
		goto bm
	case 3:
		goto iI
	}
	nF = *(*int64)(unsafe.Add(a, uint32(bD)))
	if 18444492273895866367 < uint64(nF) {
		goto iJ
	}
	nG = nF
iK:
	dX = nG
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dX
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = A1
	Fn1751(m, b+7312, b+960, b+944, b+928, 15, b+3504)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = A3
	goto eY
ad:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kX
	Fn2647(m, b+5024, b+880, 69360, 1161440)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = zN
	zO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = zO
	CG = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = CG
	zP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = zP
	CH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = CH
	CI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = CI
	zQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = zQ
	CJ = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	zR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = zR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = CJ
	CK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	zS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = zS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = CK
	CL = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	zT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = zT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = CL
	CM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	zU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = zU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = CM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
	kZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bN
	ba = b + 864
	k0 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	k1 = k0 + -1
	if 3 < uint64(k1) {
		goto bo
	}
	switch base.I32_wrap_i64(k1) {
	default:
	case 1, 2:
		goto bo
	case 3:
		goto iL
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(ba)))
	if 18444492273895866367 < uint64(k2) {
		goto iM
	}
	k3 = k2
iN:
	du = k3
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = du
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = zW
	bb = b + 848
	k5 = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	k6 = k5 + -1
	if 3 < uint64(k6) {
		goto bq
	}
	switch base.I32_wrap_i64(k6) {
	default:
	case 1, 2:
		goto bq
	case 3:
		goto iO
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(bb)))
	if 18444492273895866367 < uint64(k7) {
		goto iP
	}
	k8 = k7
iQ:
	dv = k8
br:
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dv
	zX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = zY
	bc = b + 832
	la = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	lb = la + -1
	if 3 < uint64(lb) {
		goto bs
	}
	switch base.I32_wrap_i64(lb) {
	default:
	case 1, 2:
		goto bs
	case 3:
		goto iR
	}
	lc = *(*int64)(unsafe.Add(a, uint32(bc)))
	if 18444492273895866367 < uint64(lc) {
		goto iS
	}
	ld = lc
iT:
	dw = ld
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dw
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z0
	bd = b + 816
	lf = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	lg = lf + -1
	if 3 < uint64(lg) {
		goto bu
	}
	switch base.I32_wrap_i64(lg) {
	default:
	case 1, 2:
		goto bu
	case 3:
		goto iU
	}
	lh = *(*int64)(unsafe.Add(a, uint32(bd)))
	if 18444492273895866367 < uint64(lh) {
		goto iV
	}
	li = lh
iW:
	dx = li
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = dx
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z2
	be = b + 800
	lk = *(*int64)(unsafe.Add(a, uint32(be)+8))
	ll = lk + -1
	if 3 < uint64(ll) {
		goto bw
	}
	switch base.I32_wrap_i64(ll) {
	default:
	case 1, 2:
		goto bw
	case 3:
		goto iX
	}
	lm = *(*int64)(unsafe.Add(a, uint32(be)))
	if 18444492273895866367 < uint64(lm) {
		goto iY
	}
	ln = lm
iZ:
	dy = ln
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dy
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z4
	bf = b + 784
	lp = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	lq = lp + -1
	if 3 < uint64(lq) {
		goto by
	}
	switch base.I32_wrap_i64(lq) {
	default:
	case 1, 2:
		goto by
	case 3:
		goto i0
	}
	lr = *(*int64)(unsafe.Add(a, uint32(bf)))
	if 18444492273895866367 < uint64(lr) {
		goto i1
	}
	ls = lr
i2:
	dz = ls
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dz
	z5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z6
	bg = b + 768
	lu = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	lv = lu + -1
	if 3 < uint64(lv) {
		goto bA
	}
	switch base.I32_wrap_i64(lv) {
	default:
	case 1, 2:
		goto bA
	case 3:
		goto i3
	}
	lw = *(*int64)(unsafe.Add(a, uint32(bg)))
	if 18444492273895866367 < uint64(lw) {
		goto i4
	}
	lx = lw
i5:
	dA = lx
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dA
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z8
	bh = b + 752
	lz = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	lA = lz + -1
	if 3 < uint64(lA) {
		goto bC
	}
	switch base.I32_wrap_i64(lA) {
	default:
	case 1, 2:
		goto bC
	case 3:
		goto i6
	}
	lB = *(*int64)(unsafe.Add(a, uint32(bh)))
	if 18444492273895866367 < uint64(lB) {
		goto i7
	}
	lC = lB
i8:
	dB = lC
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dB
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Aa
	bi = b + 736
	lE = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	lF = lE + -1
	if 3 < uint64(lF) {
		goto bE
	}
	switch base.I32_wrap_i64(lF) {
	default:
	case 1, 2:
		goto bE
	case 3:
		goto i9
	}
	lG = *(*int64)(unsafe.Add(a, uint32(bi)))
	if 18444492273895866367 < uint64(lG) {
		goto ja
	}
	lH = lG
jb:
	dC = lH
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dC
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Ac
	bj = b + 720
	lJ = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	lK = lJ + -1
	if 3 < uint64(lK) {
		goto bG
	}
	switch base.I32_wrap_i64(lK) {
	default:
	case 1, 2:
		goto bG
	case 3:
		goto jc
	}
	lL = *(*int64)(unsafe.Add(a, uint32(bj)))
	if 18444492273895866367 < uint64(lL) {
		goto jd
	}
	lM = lL
je:
	dD = lM
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dD
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Ae
	bk = b + 704
	lO = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	lP = lO + -1
	if 3 < uint64(lP) {
		goto bI
	}
	switch base.I32_wrap_i64(lP) {
	default:
	case 1, 2:
		goto bI
	case 3:
		goto jf
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(bk)))
	if 18444492273895866367 < uint64(lQ) {
		goto jg
	}
	lR = lQ
jh:
	dE = lR
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dE
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Ag
	bl = b + 688
	lT = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	lU = lT + -1
	if 3 < uint64(lU) {
		goto bK
	}
	switch base.I32_wrap_i64(lU) {
	default:
	case 1, 2:
		goto bK
	case 3:
		goto ji
	}
	lV = *(*int64)(unsafe.Add(a, uint32(bl)))
	if 18444492273895866367 < uint64(lV) {
		goto jj
	}
	lW = lV
jk:
	dF = lW
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = dF
	lY = 4681205939628408832
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = lY
	lZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lZ
	bm = b + 672
	l5 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	l6 = l5 + -1
	if 3 < uint64(l6) {
		goto bM
	}
	switch base.I32_wrap_i64(l6) {
	default:
	case 1, 2:
		goto bM
	case 3:
		goto jl
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(bm)))
	if 18444492273895866367 < uint64(l7) {
		goto jm
	}
	l8 = l7
jn:
	dG = l8
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dG
	ma = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ma
	mb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mb
	bn = b + 656
	mc = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	md = mc + -1
	if 3 < uint64(md) {
		goto bO
	}
	switch base.I32_wrap_i64(md) {
	default:
	case 1, 2:
		goto bO
	case 3:
		goto jo
	}
	me = *(*int64)(unsafe.Add(a, uint32(bn)))
	if 18444492273895866367 < uint64(me) {
		goto jp
	}
	mf = me
jq:
	dH = mf
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dH
	mh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = mh
	mi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mi
	bo = b + 640
	mj = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	mk = mj + -1
	if 3 < uint64(mk) {
		goto bQ
	}
	switch base.I32_wrap_i64(mk) {
	default:
	case 1, 2:
		goto bQ
	case 3:
		goto jr
	}
	ml = *(*int64)(unsafe.Add(a, uint32(bo)))
	if 18444492273895866367 < uint64(ml) {
		goto js
	}
	mm = ml
jt:
	dI = mm
bR:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dI
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Aj
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Am
	Fn1751(m, b+7312, b+624, b+608, b+592, 15, b+3784)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ao
	goto eX
dM:
	if kW == 0 {
		goto ae
	}
	zK = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = zL
	tE = Fn2522(m, b+896)
	a = m.M
	if tE == 0 {
		goto ae
	}
	goto ad
bS:
	du = k0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q8)) | -2251799813685248
	goto bp
bo:
	CN = *(*float64)(unsafe.Add(a, uint32(ba)))
	q8 = CN
	goto bS
iL:
	S = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.F64_ge(S, float64(0)) == 0 {
		goto ju
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		q8 = S
		goto bS
	}
ju:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto bT
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto bT
	}
	f1 = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
jv:
	du = base.I64_extend_i32_u(f1) | -2212217395085312
	goto bp
iM:
	k3 = 9221120237041090560
	goto iN
bT:
	tG = 0
	fZ = Fn2516(m, tG, 4)
	a = m.M
	tH = *(*int32)(unsafe.Add(a, _consts[67]))
	cl = fZ + tH
	k4 = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = k4
	*(*int32)(unsafe.Add(a, uint32(cl))) = base.F64_lt(S, float64(0))
	if uint64(k4) < 4294967296 {
		goto jw
	}
	f0 = 2
jx:
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = f0
	f1 = fZ
	goto jv
jw:
	f0 = 1
	goto jx
bU:
	dv = k5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q9)) | -2251799813685248
	goto br
bq:
	CO = *(*float64)(unsafe.Add(a, uint32(bb)))
	q9 = CO
	goto bU
iO:
	T = *(*float64)(unsafe.Add(a, uint32(bb)))
	if base.F64_ge(T, float64(0)) == 0 {
		goto jy
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		q9 = T
		goto bU
	}
jy:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto bV
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto bV
	}
	f4 = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
jz:
	dv = base.I64_extend_i32_u(f4) | -2212217395085312
	goto br
iP:
	k8 = 9221120237041090560
	goto iQ
bV:
	tI = 0
	f2 = Fn2516(m, tI, 4)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, _consts[67]))
	cm = f2 + tJ
	k9 = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = k9
	*(*int32)(unsafe.Add(a, uint32(cm))) = base.F64_lt(T, float64(0))
	if uint64(k9) < 4294967296 {
		goto jA
	}
	f3 = 2
jB:
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = f3
	f4 = f2
	goto jz
jA:
	f3 = 1
	goto jB
bW:
	dw = la<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ra)) | -2251799813685248
	goto bt
bs:
	CP = *(*float64)(unsafe.Add(a, uint32(bc)))
	ra = CP
	goto bW
iR:
	U = *(*float64)(unsafe.Add(a, uint32(bc)))
	if base.F64_ge(U, float64(0)) == 0 {
		goto jC
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		ra = U
		goto bW
	}
jC:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto bX
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto bX
	}
	f7 = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
jD:
	dw = base.I64_extend_i32_u(f7) | -2212217395085312
	goto bt
iS:
	ld = 9221120237041090560
	goto iT
bX:
	tK = 0
	f5 = Fn2516(m, tK, 4)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, _consts[67]))
	cn = f5 + tL
	le = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = le
	*(*int32)(unsafe.Add(a, uint32(cn))) = base.F64_lt(U, float64(0))
	if uint64(le) < 4294967296 {
		goto jE
	}
	f6 = 2
jF:
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = f6
	f7 = f5
	goto jD
jE:
	f6 = 1
	goto jF
bY:
	dx = lf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rb)) | -2251799813685248
	goto bv
bu:
	CQ = *(*float64)(unsafe.Add(a, uint32(bd)))
	rb = CQ
	goto bY
iU:
	V = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_ge(V, float64(0)) == 0 {
		goto jG
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		rb = V
		goto bY
	}
jG:
	if base.F64_ge(V, float64(2.251799813685248e+15)) == 0 {
		goto bZ
	}
	if base.F64_lt(V, float64(2.251804108652544e+15)) == 0 {
		goto bZ
	}
	ga = base.I32_trunc_sat_f64_u(base.F64_add(V, float64(-2.251799813685248e+15)))
jH:
	dx = base.I64_extend_i32_u(ga) | -2212217395085312
	goto bv
iV:
	li = 9221120237041090560
	goto iW
bZ:
	tM = 0
	f8 = Fn2516(m, tM, 4)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, _consts[67]))
	co = f8 + tN
	lj = base.I64_trunc_sat_f64_u(base.F64_abs(V))
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = lj
	*(*int32)(unsafe.Add(a, uint32(co))) = base.F64_lt(V, float64(0))
	if uint64(lj) < 4294967296 {
		goto jI
	}
	f9 = 2
jJ:
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = f9
	ga = f8
	goto jH
jI:
	f9 = 1
	goto jJ
b0:
	dy = lk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rc)) | -2251799813685248
	goto bx
bw:
	CR = *(*float64)(unsafe.Add(a, uint32(be)))
	rc = CR
	goto b0
iX:
	W = *(*float64)(unsafe.Add(a, uint32(be)))
	if base.F64_ge(W, float64(0)) == 0 {
		goto jK
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		rc = W
		goto b0
	}
jK:
	if base.F64_ge(W, float64(2.251799813685248e+15)) == 0 {
		goto b1
	}
	if base.F64_lt(W, float64(2.251804108652544e+15)) == 0 {
		goto b1
	}
	gd = base.I32_trunc_sat_f64_u(base.F64_add(W, float64(-2.251799813685248e+15)))
jL:
	dy = base.I64_extend_i32_u(gd) | -2212217395085312
	goto bx
iY:
	ln = 9221120237041090560
	goto iZ
b1:
	tO = 0
	gb = Fn2516(m, tO, 4)
	a = m.M
	tP = *(*int32)(unsafe.Add(a, _consts[67]))
	cp = gb + tP
	lo = base.I64_trunc_sat_f64_u(base.F64_abs(W))
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = lo
	*(*int32)(unsafe.Add(a, uint32(cp))) = base.F64_lt(W, float64(0))
	if uint64(lo) < 4294967296 {
		goto jM
	}
	gc = 2
jN:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = gc
	gd = gb
	goto jL
jM:
	gc = 1
	goto jN
b2:
	dz = lp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rd)) | -2251799813685248
	goto bz
by:
	CS = *(*float64)(unsafe.Add(a, uint32(bf)))
	rd = CS
	goto b2
i0:
	X = *(*float64)(unsafe.Add(a, uint32(bf)))
	if base.F64_ge(X, float64(0)) == 0 {
		goto jO
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		rd = X
		goto b2
	}
jO:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto b3
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto b3
	}
	gg = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
jP:
	dz = base.I64_extend_i32_u(gg) | -2212217395085312
	goto bz
i1:
	ls = 9221120237041090560
	goto i2
b3:
	tQ = 0
	ge = Fn2516(m, tQ, 4)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, _consts[67]))
	cq = ge + tR
	lt = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = lt
	*(*int32)(unsafe.Add(a, uint32(cq))) = base.F64_lt(X, float64(0))
	if uint64(lt) < 4294967296 {
		goto jQ
	}
	gf = 2
jR:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = gf
	gg = ge
	goto jP
jQ:
	gf = 1
	goto jR
b4:
	dA = lu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(re)) | -2251799813685248
	goto bB
bA:
	CT = *(*float64)(unsafe.Add(a, uint32(bg)))
	re = CT
	goto b4
i3:
	Y = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.F64_ge(Y, float64(0)) == 0 {
		goto jS
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		re = Y
		goto b4
	}
jS:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto b5
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto b5
	}
	gj = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
jT:
	dA = base.I64_extend_i32_u(gj) | -2212217395085312
	goto bB
i4:
	lx = 9221120237041090560
	goto i5
b5:
	tS = 0
	gh = Fn2516(m, tS, 4)
	a = m.M
	tT = *(*int32)(unsafe.Add(a, _consts[67]))
	cr = gh + tT
	ly = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = ly
	*(*int32)(unsafe.Add(a, uint32(cr))) = base.F64_lt(Y, float64(0))
	if uint64(ly) < 4294967296 {
		goto jU
	}
	gi = 2
jV:
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = gi
	gj = gh
	goto jT
jU:
	gi = 1
	goto jV
b6:
	dB = lz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rf)) | -2251799813685248
	goto bD
bC:
	CU = *(*float64)(unsafe.Add(a, uint32(bh)))
	rf = CU
	goto b6
i6:
	Z = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.F64_ge(Z, float64(0)) == 0 {
		goto jW
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		rf = Z
		goto b6
	}
jW:
	if base.F64_ge(Z, float64(2.251799813685248e+15)) == 0 {
		goto b7
	}
	if base.F64_lt(Z, float64(2.251804108652544e+15)) == 0 {
		goto b7
	}
	gm = base.I32_trunc_sat_f64_u(base.F64_add(Z, float64(-2.251799813685248e+15)))
jX:
	dB = base.I64_extend_i32_u(gm) | -2212217395085312
	goto bD
i7:
	lC = 9221120237041090560
	goto i8
b7:
	tU = 0
	gk = Fn2516(m, tU, 4)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, _consts[67]))
	cs = gk + tV
	lD = base.I64_trunc_sat_f64_u(base.F64_abs(Z))
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = lD
	*(*int32)(unsafe.Add(a, uint32(cs))) = base.F64_lt(Z, float64(0))
	if uint64(lD) < 4294967296 {
		goto jY
	}
	gl = 2
jZ:
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = gl
	gm = gk
	goto jX
jY:
	gl = 1
	goto jZ
b8:
	dC = lE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rg)) | -2251799813685248
	goto bF
bE:
	CV = *(*float64)(unsafe.Add(a, uint32(bi)))
	rg = CV
	goto b8
i9:
	aa = *(*float64)(unsafe.Add(a, uint32(bi)))
	if base.F64_ge(aa, float64(0)) == 0 {
		goto j0
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		rg = aa
		goto b8
	}
j0:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto b9
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto b9
	}
	gq = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
j1:
	dC = base.I64_extend_i32_u(gq) | -2212217395085312
	goto bF
ja:
	lH = 9221120237041090560
	goto jb
b9:
	tW = 0
	gn = Fn2516(m, tW, 4)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, _consts[67]))
	ct = gn + tX
	lI = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = lI
	*(*int32)(unsafe.Add(a, uint32(ct))) = base.F64_lt(aa, float64(0))
	if uint64(lI) < 4294967296 {
		goto j2
	}
	gp = 2
j3:
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = gp
	gq = gn
	goto j1
j2:
	gp = 1
	goto j3
ca:
	dD = lJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rh)) | -2251799813685248
	goto bH
bG:
	CW = *(*float64)(unsafe.Add(a, uint32(bj)))
	rh = CW
	goto ca
jc:
	ab = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.F64_ge(ab, float64(0)) == 0 {
		goto j4
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		rh = ab
		goto ca
	}
j4:
	if base.F64_ge(ab, float64(2.251799813685248e+15)) == 0 {
		goto cb
	}
	if base.F64_lt(ab, float64(2.251804108652544e+15)) == 0 {
		goto cb
	}
	gt = base.I32_trunc_sat_f64_u(base.F64_add(ab, float64(-2.251799813685248e+15)))
j5:
	dD = base.I64_extend_i32_u(gt) | -2212217395085312
	goto bH
jd:
	lM = 9221120237041090560
	goto je
cb:
	tY = 0
	gr = Fn2516(m, tY, 4)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, _consts[67]))
	cu = gr + tZ
	lN = base.I64_trunc_sat_f64_u(base.F64_abs(ab))
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(cu))) = base.F64_lt(ab, float64(0))
	if uint64(lN) < 4294967296 {
		goto j6
	}
	gs = 2
j7:
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = gs
	gt = gr
	goto j5
j6:
	gs = 1
	goto j7
cc:
	dE = lO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ri)) | -2251799813685248
	goto bJ
bI:
	CX = *(*float64)(unsafe.Add(a, uint32(bk)))
	ri = CX
	goto cc
jf:
	ac = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.F64_ge(ac, float64(0)) == 0 {
		goto j8
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		ri = ac
		goto cc
	}
j8:
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto cd
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto cd
	}
	gw = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
j9:
	dE = base.I64_extend_i32_u(gw) | -2212217395085312
	goto bJ
jg:
	lR = 9221120237041090560
	goto jh
cd:
	t0 = 0
	gu = Fn2516(m, t0, 4)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, _consts[67]))
	cv = gu + t1
	lS = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = lS
	*(*int32)(unsafe.Add(a, uint32(cv))) = base.F64_lt(ac, float64(0))
	if uint64(lS) < 4294967296 {
		goto ka
	}
	gv = 2
kb:
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = gv
	gw = gu
	goto j9
ka:
	gv = 1
	goto kb
ce:
	dF = lT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rj)) | -2251799813685248
	goto bL
bK:
	CY = *(*float64)(unsafe.Add(a, uint32(bl)))
	rj = CY
	goto ce
ji:
	ad = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_ge(ad, float64(0)) == 0 {
		goto kc
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		rj = ad
		goto ce
	}
kc:
	if base.F64_ge(ad, float64(2.251799813685248e+15)) == 0 {
		goto cf
	}
	if base.F64_lt(ad, float64(2.251804108652544e+15)) == 0 {
		goto cf
	}
	gz = base.I32_trunc_sat_f64_u(base.F64_add(ad, float64(-2.251799813685248e+15)))
kd:
	dF = base.I64_extend_i32_u(gz) | -2212217395085312
	goto bL
jj:
	lW = 9221120237041090560
	goto jk
cf:
	t2 = 0
	gx = Fn2516(m, t2, 4)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, _consts[67]))
	cw = gx + t3
	lX = base.I64_trunc_sat_f64_u(base.F64_abs(ad))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = lX
	*(*int32)(unsafe.Add(a, uint32(cw))) = base.F64_lt(ad, float64(0))
	if uint64(lX) < 4294967296 {
		goto ke
	}
	gy = 2
kf:
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = gy
	gz = gx
	goto kd
ke:
	gy = 1
	goto kf
cg:
	dG = l5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rk)) | -2251799813685248
	goto bN
bM:
	CZ = *(*float64)(unsafe.Add(a, uint32(bm)))
	rk = CZ
	goto cg
jl:
	ae = *(*float64)(unsafe.Add(a, uint32(bm)))
	if base.F64_ge(ae, float64(0)) == 0 {
		goto kg
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		rk = ae
		goto cg
	}
kg:
	if base.F64_ge(ae, float64(2.251799813685248e+15)) == 0 {
		goto ch
	}
	if base.F64_lt(ae, float64(2.251804108652544e+15)) == 0 {
		goto ch
	}
	gC = base.I32_trunc_sat_f64_u(base.F64_add(ae, float64(-2.251799813685248e+15)))
kh:
	dG = base.I64_extend_i32_u(gC) | -2212217395085312
	goto bN
jm:
	l8 = 9221120237041090560
	goto jn
ch:
	t4 = 0
	gA = Fn2516(m, t4, 4)
	a = m.M
	t5 = *(*int32)(unsafe.Add(a, _consts[67]))
	cx = gA + t5
	l9 = base.I64_trunc_sat_f64_u(base.F64_abs(ae))
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(cx))) = base.F64_lt(ae, float64(0))
	if uint64(l9) < 4294967296 {
		goto ki
	}
	gB = 2
kj:
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = gB
	gC = gA
	goto kh
ki:
	gB = 1
	goto kj
ci:
	dH = mc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rl)) | -2251799813685248
	goto bP
bO:
	C0 = *(*float64)(unsafe.Add(a, uint32(bn)))
	rl = C0
	goto ci
jo:
	af = *(*float64)(unsafe.Add(a, uint32(bn)))
	if base.F64_ge(af, float64(0)) == 0 {
		goto kk
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		rl = af
		goto ci
	}
kk:
	if base.F64_ge(af, float64(2.251799813685248e+15)) == 0 {
		goto cj
	}
	if base.F64_lt(af, float64(2.251804108652544e+15)) == 0 {
		goto cj
	}
	gF = base.I32_trunc_sat_f64_u(base.F64_add(af, float64(-2.251799813685248e+15)))
kl:
	dH = base.I64_extend_i32_u(gF) | -2212217395085312
	goto bP
jp:
	mf = 9221120237041090560
	goto jq
cj:
	t6 = 0
	gD = Fn2516(m, t6, 4)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, _consts[67]))
	cy = gD + t7
	mg = base.I64_trunc_sat_f64_u(base.F64_abs(af))
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = mg
	*(*int32)(unsafe.Add(a, uint32(cy))) = base.F64_lt(af, float64(0))
	if uint64(mg) < 4294967296 {
		goto km
	}
	gE = 2
kn:
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = gE
	gF = gD
	goto kl
km:
	gE = 1
	goto kn
ck:
	dI = mj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rm)) | -2251799813685248
	goto bR
bQ:
	C1 = *(*float64)(unsafe.Add(a, uint32(bo)))
	rm = C1
	goto ck
jr:
	ag = *(*float64)(unsafe.Add(a, uint32(bo)))
	if base.F64_ge(ag, float64(0)) == 0 {
		goto ko
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		rm = ag
		goto ck
	}
ko:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto cl
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto cl
	}
	gI = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
kp:
	dI = base.I64_extend_i32_u(gI) | -2212217395085312
	goto bR
js:
	mm = 9221120237041090560
	goto jt
cl:
	t8 = 0
	gG = Fn2516(m, t8, 4)
	a = m.M
	t9 = *(*int32)(unsafe.Add(a, _consts[67]))
	cz = gG + t9
	mn = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = mn
	*(*int32)(unsafe.Add(a, uint32(cz))) = base.F64_lt(ag, float64(0))
	if uint64(mn) < 4294967296 {
		goto kq
	}
	gH = 2
kr:
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gH
	gI = gG
	goto kp
kq:
	gH = 1
	goto kr
cm:
	dJ = mp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rn)) | -2251799813685248
	goto aV
aU:
	C9 = *(*float64)(unsafe.Add(a, uint32(bp)))
	rn = C9
	goto cm
h1:
	ah = *(*float64)(unsafe.Add(a, uint32(bp)))
	if base.F64_ge(ah, float64(0)) == 0 {
		goto ks
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		rn = ah
		goto cm
	}
ks:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto cn
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto cn
	}
	gL = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
kt:
	dJ = base.I64_extend_i32_u(gL) | -2212217395085312
	goto aV
h2:
	ms = 9221120237041090560
	goto h3
cn:
	uc = 0
	gJ = Fn2516(m, uc, 4)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, _consts[67]))
	cA = gJ + ud
	mt = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = mt
	*(*int32)(unsafe.Add(a, uint32(cA))) = base.F64_lt(ah, float64(0))
	if uint64(mt) < 4294967296 {
		goto ku
	}
	gK = 2
kv:
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = gK
	gL = gJ
	goto kt
ku:
	gK = 1
	goto kv
co:
	dK = mu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ro)) | -2251799813685248
	goto aX
aW:
	Da = *(*float64)(unsafe.Add(a, uint32(bq)))
	ro = Da
	goto co
h4:
	ai = *(*float64)(unsafe.Add(a, uint32(bq)))
	if base.F64_ge(ai, float64(0)) == 0 {
		goto kw
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		ro = ai
		goto co
	}
kw:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto cp
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto cp
	}
	gO = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
kx:
	dK = base.I64_extend_i32_u(gO) | -2212217395085312
	goto aX
h5:
	mx = 9221120237041090560
	goto h6
cp:
	ue = 0
	gM = Fn2516(m, ue, 4)
	a = m.M
	uf = *(*int32)(unsafe.Add(a, _consts[67]))
	cB = gM + uf
	my = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = my
	*(*int32)(unsafe.Add(a, uint32(cB))) = base.F64_lt(ai, float64(0))
	if uint64(my) < 4294967296 {
		goto ky
	}
	gN = 2
kz:
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = gN
	gO = gM
	goto kx
ky:
	gN = 1
	goto kz
cq:
	dL = mz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rp)) | -2251799813685248
	goto aZ
aY:
	Db = *(*float64)(unsafe.Add(a, uint32(br)))
	rp = Db
	goto cq
h7:
	aj = *(*float64)(unsafe.Add(a, uint32(br)))
	if base.F64_ge(aj, float64(0)) == 0 {
		goto kA
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		rp = aj
		goto cq
	}
kA:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto cr
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto cr
	}
	gR = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
kB:
	dL = base.I64_extend_i32_u(gR) | -2212217395085312
	goto aZ
h8:
	mC = 9221120237041090560
	goto h9
cr:
	ug = 0
	gP = Fn2516(m, ug, 4)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, _consts[67]))
	cC = gP + uh
	mD = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = mD
	*(*int32)(unsafe.Add(a, uint32(cC))) = base.F64_lt(aj, float64(0))
	if uint64(mD) < 4294967296 {
		goto kC
	}
	gQ = 2
kD:
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = gQ
	gR = gP
	goto kB
kC:
	gQ = 1
	goto kD
cs:
	dM = mE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rq)) | -2251799813685248
	goto a1
a0:
	Dc = *(*float64)(unsafe.Add(a, uint32(bs)))
	rq = Dc
	goto cs
ia:
	ak = *(*float64)(unsafe.Add(a, uint32(bs)))
	if base.F64_ge(ak, float64(0)) == 0 {
		goto kE
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		rq = ak
		goto cs
	}
kE:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto ct
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto ct
	}
	gU = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
kF:
	dM = base.I64_extend_i32_u(gU) | -2212217395085312
	goto a1
ib:
	mH = 9221120237041090560
	goto ic
ct:
	ui = 0
	gS = Fn2516(m, ui, 4)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, _consts[67]))
	cD = gS + uj
	mI = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = mI
	*(*int32)(unsafe.Add(a, uint32(cD))) = base.F64_lt(ak, float64(0))
	if uint64(mI) < 4294967296 {
		goto kG
	}
	gT = 2
kH:
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = gT
	gU = gS
	goto kF
kG:
	gT = 1
	goto kH
cu:
	dN = mJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rr)) | -2251799813685248
	goto a3
a2:
	Dd = *(*float64)(unsafe.Add(a, uint32(bt)))
	rr = Dd
	goto cu
id:
	al = *(*float64)(unsafe.Add(a, uint32(bt)))
	if base.F64_ge(al, float64(0)) == 0 {
		goto kI
	}
	if base.F64_lt(al, float64(4.294967296e+09)) != 0 {
		rr = al
		goto cu
	}
kI:
	if base.F64_ge(al, float64(2.251799813685248e+15)) == 0 {
		goto cv
	}
	if base.F64_lt(al, float64(2.251804108652544e+15)) == 0 {
		goto cv
	}
	gX = base.I32_trunc_sat_f64_u(base.F64_add(al, float64(-2.251799813685248e+15)))
kJ:
	dN = base.I64_extend_i32_u(gX) | -2212217395085312
	goto a3
ie:
	mM = 9221120237041090560
	goto ig
cv:
	uk = 0
	gV = Fn2516(m, uk, 4)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, _consts[67]))
	cE = gV + ul
	mN = base.I64_trunc_sat_f64_u(base.F64_abs(al))
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = mN
	*(*int32)(unsafe.Add(a, uint32(cE))) = base.F64_lt(al, float64(0))
	if uint64(mN) < 4294967296 {
		goto kK
	}
	gW = 2
kL:
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = gW
	gX = gV
	goto kJ
kK:
	gW = 1
	goto kL
cw:
	dO = mO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rs)) | -2251799813685248
	goto a5
a4:
	De = *(*float64)(unsafe.Add(a, uint32(bu)))
	rs = De
	goto cw
ih:
	am = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_ge(am, float64(0)) == 0 {
		goto kM
	}
	if base.F64_lt(am, float64(4.294967296e+09)) != 0 {
		rs = am
		goto cw
	}
kM:
	if base.F64_ge(am, float64(2.251799813685248e+15)) == 0 {
		goto cx
	}
	if base.F64_lt(am, float64(2.251804108652544e+15)) == 0 {
		goto cx
	}
	g0 = base.I32_trunc_sat_f64_u(base.F64_add(am, float64(-2.251799813685248e+15)))
kN:
	dO = base.I64_extend_i32_u(g0) | -2212217395085312
	goto a5
ii:
	mR = 9221120237041090560
	goto ij
cx:
	um = 0
	gY = Fn2516(m, um, 4)
	a = m.M
	un = *(*int32)(unsafe.Add(a, _consts[67]))
	cF = gY + un
	mS = base.I64_trunc_sat_f64_u(base.F64_abs(am))
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = mS
	*(*int32)(unsafe.Add(a, uint32(cF))) = base.F64_lt(am, float64(0))
	if uint64(mS) < 4294967296 {
		goto kO
	}
	gZ = 2
kP:
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = gZ
	g0 = gY
	goto kN
kO:
	gZ = 1
	goto kP
cy:
	dP = mT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rt)) | -2251799813685248
	goto a7
a6:
	Df = *(*float64)(unsafe.Add(a, uint32(bv)))
	rt = Df
	goto cy
ik:
	an = *(*float64)(unsafe.Add(a, uint32(bv)))
	if base.F64_ge(an, float64(0)) == 0 {
		goto kQ
	}
	if base.F64_lt(an, float64(4.294967296e+09)) != 0 {
		rt = an
		goto cy
	}
kQ:
	if base.F64_ge(an, float64(2.251799813685248e+15)) == 0 {
		goto cz
	}
	if base.F64_lt(an, float64(2.251804108652544e+15)) == 0 {
		goto cz
	}
	g3 = base.I32_trunc_sat_f64_u(base.F64_add(an, float64(-2.251799813685248e+15)))
kR:
	dP = base.I64_extend_i32_u(g3) | -2212217395085312
	goto a7
il:
	mW = 9221120237041090560
	goto im
cz:
	uo = 0
	g1 = Fn2516(m, uo, 4)
	a = m.M
	up = *(*int32)(unsafe.Add(a, _consts[67]))
	cG = g1 + up
	mX = base.I64_trunc_sat_f64_u(base.F64_abs(an))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = mX
	*(*int32)(unsafe.Add(a, uint32(cG))) = base.F64_lt(an, float64(0))
	if uint64(mX) < 4294967296 {
		goto kS
	}
	g2 = 2
kT:
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = g2
	g3 = g1
	goto kR
kS:
	g2 = 1
	goto kT
cA:
	dQ = mY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ru)) | -2251799813685248
	goto a9
a8:
	Dg = *(*float64)(unsafe.Add(a, uint32(bw)))
	ru = Dg
	goto cA
in:
	ao = *(*float64)(unsafe.Add(a, uint32(bw)))
	if base.F64_ge(ao, float64(0)) == 0 {
		goto kU
	}
	if base.F64_lt(ao, float64(4.294967296e+09)) != 0 {
		ru = ao
		goto cA
	}
kU:
	if base.F64_ge(ao, float64(2.251799813685248e+15)) == 0 {
		goto cB
	}
	if base.F64_lt(ao, float64(2.251804108652544e+15)) == 0 {
		goto cB
	}
	g6 = base.I32_trunc_sat_f64_u(base.F64_add(ao, float64(-2.251799813685248e+15)))
kV:
	dQ = base.I64_extend_i32_u(g6) | -2212217395085312
	goto a9
io:
	m1 = 9221120237041090560
	goto ip
cB:
	uq = 0
	g4 = Fn2516(m, uq, 4)
	a = m.M
	ur = *(*int32)(unsafe.Add(a, _consts[67]))
	cH = g4 + ur
	m2 = base.I64_trunc_sat_f64_u(base.F64_abs(ao))
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = m2
	*(*int32)(unsafe.Add(a, uint32(cH))) = base.F64_lt(ao, float64(0))
	if uint64(m2) < 4294967296 {
		goto kW
	}
	g5 = 2
kX:
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = g5
	g6 = g4
	goto kV
kW:
	g5 = 1
	goto kX
cC:
	dR = m3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rv)) | -2251799813685248
	goto bb
ba:
	Dh = *(*float64)(unsafe.Add(a, uint32(bx)))
	rv = Dh
	goto cC
iq:
	ap = *(*float64)(unsafe.Add(a, uint32(bx)))
	if base.F64_ge(ap, float64(0)) == 0 {
		goto kY
	}
	if base.F64_lt(ap, float64(4.294967296e+09)) != 0 {
		rv = ap
		goto cC
	}
kY:
	if base.F64_ge(ap, float64(2.251799813685248e+15)) == 0 {
		goto cD
	}
	if base.F64_lt(ap, float64(2.251804108652544e+15)) == 0 {
		goto cD
	}
	g9 = base.I32_trunc_sat_f64_u(base.F64_add(ap, float64(-2.251799813685248e+15)))
kZ:
	dR = base.I64_extend_i32_u(g9) | -2212217395085312
	goto bb
ir:
	m6 = 9221120237041090560
	goto is
cD:
	us = 0
	g7 = Fn2516(m, us, 4)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, _consts[67]))
	cI = g7 + ut
	m7 = base.I64_trunc_sat_f64_u(base.F64_abs(ap))
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = m7
	*(*int32)(unsafe.Add(a, uint32(cI))) = base.F64_lt(ap, float64(0))
	if uint64(m7) < 4294967296 {
		goto k0
	}
	g8 = 2
k1:
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = g8
	g9 = g7
	goto kZ
k0:
	g8 = 1
	goto k1
cE:
	dS = m8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rw)) | -2251799813685248
	goto bd
bc:
	Di = *(*float64)(unsafe.Add(a, uint32(by)))
	rw = Di
	goto cE
it:
	aq = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.F64_ge(aq, float64(0)) == 0 {
		goto k2
	}
	if base.F64_lt(aq, float64(4.294967296e+09)) != 0 {
		rw = aq
		goto cE
	}
k2:
	if base.F64_ge(aq, float64(2.251799813685248e+15)) == 0 {
		goto cF
	}
	if base.F64_lt(aq, float64(2.251804108652544e+15)) == 0 {
		goto cF
	}
	hc = base.I32_trunc_sat_f64_u(base.F64_add(aq, float64(-2.251799813685248e+15)))
k3:
	dS = base.I64_extend_i32_u(hc) | -2212217395085312
	goto bd
iu:
	nb = 9221120237041090560
	goto iv
cF:
	uu = 0
	ha = Fn2516(m, uu, 4)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, _consts[67]))
	cJ = ha + uv
	nc = base.I64_trunc_sat_f64_u(base.F64_abs(aq))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = nc
	*(*int32)(unsafe.Add(a, uint32(cJ))) = base.F64_lt(aq, float64(0))
	if uint64(nc) < 4294967296 {
		goto k4
	}
	hb = 2
k5:
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = hb
	hc = ha
	goto k3
k4:
	hb = 1
	goto k5
cG:
	dT = nd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rx)) | -2251799813685248
	goto bf
be:
	Dj = *(*float64)(unsafe.Add(a, uint32(bz)))
	rx = Dj
	goto cG
iw:
	ar = *(*float64)(unsafe.Add(a, uint32(bz)))
	if base.F64_ge(ar, float64(0)) == 0 {
		goto k6
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) != 0 {
		rx = ar
		goto cG
	}
k6:
	if base.F64_ge(ar, float64(2.251799813685248e+15)) == 0 {
		goto cH
	}
	if base.F64_lt(ar, float64(2.251804108652544e+15)) == 0 {
		goto cH
	}
	hf = base.I32_trunc_sat_f64_u(base.F64_add(ar, float64(-2.251799813685248e+15)))
k7:
	dT = base.I64_extend_i32_u(hf) | -2212217395085312
	goto bf
ix:
	ng = 9221120237041090560
	goto iy
cH:
	uw = 0
	hd = Fn2516(m, uw, 4)
	a = m.M
	ux = *(*int32)(unsafe.Add(a, _consts[67]))
	cK = hd + ux
	nh = base.I64_trunc_sat_f64_u(base.F64_abs(ar))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = nh
	*(*int32)(unsafe.Add(a, uint32(cK))) = base.F64_lt(ar, float64(0))
	if uint64(nh) < 4294967296 {
		goto k8
	}
	he = 2
k9:
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = he
	hf = hd
	goto k7
k8:
	he = 1
	goto k9
cI:
	dU = ni<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ry)) | -2251799813685248
	goto bh
bg:
	Dk = *(*float64)(unsafe.Add(a, uint32(bA)))
	ry = Dk
	goto cI
iz:
	as = *(*float64)(unsafe.Add(a, uint32(bA)))
	if base.F64_ge(as, float64(0)) == 0 {
		goto la
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		ry = as
		goto cI
	}
la:
	if base.F64_ge(as, float64(2.251799813685248e+15)) == 0 {
		goto cJ
	}
	if base.F64_lt(as, float64(2.251804108652544e+15)) == 0 {
		goto cJ
	}
	hi = base.I32_trunc_sat_f64_u(base.F64_add(as, float64(-2.251799813685248e+15)))
lb:
	dU = base.I64_extend_i32_u(hi) | -2212217395085312
	goto bh
iA:
	nl = 9221120237041090560
	goto iB
cJ:
	uy = 0
	hg = Fn2516(m, uy, 4)
	a = m.M
	uz = *(*int32)(unsafe.Add(a, _consts[67]))
	cL = hg + uz
	nm = base.I64_trunc_sat_f64_u(base.F64_abs(as))
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = nm
	*(*int32)(unsafe.Add(a, uint32(cL))) = base.F64_lt(as, float64(0))
	if uint64(nm) < 4294967296 {
		goto lc
	}
	hh = 2
ld:
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = hh
	hi = hg
	goto lb
lc:
	hh = 1
	goto ld
cK:
	dV = np<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rz)) | -2251799813685248
	goto bj
bi:
	Dl = *(*float64)(unsafe.Add(a, uint32(bB)))
	rz = Dl
	goto cK
iC:
	at = *(*float64)(unsafe.Add(a, uint32(bB)))
	if base.F64_ge(at, float64(0)) == 0 {
		goto le
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		rz = at
		goto cK
	}
le:
	if base.F64_ge(at, float64(2.251799813685248e+15)) == 0 {
		goto cL
	}
	if base.F64_lt(at, float64(2.251804108652544e+15)) == 0 {
		goto cL
	}
	hl = base.I32_trunc_sat_f64_u(base.F64_add(at, float64(-2.251799813685248e+15)))
lf:
	dV = base.I64_extend_i32_u(hl) | -2212217395085312
	goto bj
iD:
	ns = 9221120237041090560
	goto iE
cL:
	uA = 0
	hj = Fn2516(m, uA, 4)
	a = m.M
	uB = *(*int32)(unsafe.Add(a, _consts[67]))
	cM = hj + uB
	nt = base.I64_trunc_sat_f64_u(base.F64_abs(at))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = nt
	*(*int32)(unsafe.Add(a, uint32(cM))) = base.F64_lt(at, float64(0))
	if uint64(nt) < 4294967296 {
		goto lg
	}
	hk = 2
lh:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = hk
	hl = hj
	goto lf
lg:
	hk = 1
	goto lh
cM:
	dW = nw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rA)) | -2251799813685248
	goto bl
bk:
	Dm = *(*float64)(unsafe.Add(a, uint32(bC)))
	rA = Dm
	goto cM
iF:
	au = *(*float64)(unsafe.Add(a, uint32(bC)))
	if base.F64_ge(au, float64(0)) == 0 {
		goto li
	}
	if base.F64_lt(au, float64(4.294967296e+09)) != 0 {
		rA = au
		goto cM
	}
li:
	if base.F64_ge(au, float64(2.251799813685248e+15)) == 0 {
		goto cN
	}
	if base.F64_lt(au, float64(2.251804108652544e+15)) == 0 {
		goto cN
	}
	ho = base.I32_trunc_sat_f64_u(base.F64_add(au, float64(-2.251799813685248e+15)))
lj:
	dW = base.I64_extend_i32_u(ho) | -2212217395085312
	goto bl
iG:
	nz = 9221120237041090560
	goto iH
cN:
	uC = 0
	hm = Fn2516(m, uC, 4)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, _consts[67]))
	cN = hm + uD
	nA = base.I64_trunc_sat_f64_u(base.F64_abs(au))
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = nA
	*(*int32)(unsafe.Add(a, uint32(cN))) = base.F64_lt(au, float64(0))
	if uint64(nA) < 4294967296 {
		goto lk
	}
	hn = 2
ll:
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = hn
	ho = hm
	goto lj
lk:
	hn = 1
	goto ll
cO:
	dX = nD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(rB)) | -2251799813685248
	goto bn
bm:
	Dn = *(*float64)(unsafe.Add(a, uint32(bD)))
	rB = Dn
	goto cO
iI:
	av = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_ge(av, float64(0)) == 0 {
		goto lm
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		rB = av
		goto cO
	}
lm:
	if base.F64_ge(av, float64(2.251799813685248e+15)) == 0 {
		goto cP
	}
	if base.F64_lt(av, float64(2.251804108652544e+15)) == 0 {
		goto cP
	}
	hr = base.I32_trunc_sat_f64_u(base.F64_add(av, float64(-2.251799813685248e+15)))
ln:
	dX = base.I64_extend_i32_u(hr) | -2212217395085312
	goto bn
iJ:
	nG = 9221120237041090560
	goto iK
cP:
	uE = 0
	hp = Fn2516(m, uE, 4)
	a = m.M
	uF = *(*int32)(unsafe.Add(a, _consts[67]))
	cO = hp + uF
	nH = base.I64_trunc_sat_f64_u(base.F64_abs(av))
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = nH
	*(*int32)(unsafe.Add(a, uint32(cO))) = base.F64_lt(av, float64(0))
	if uint64(nH) < 4294967296 {
		goto lo
	}
	hq = 2
lp:
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = hq
	hr = hp
	goto ln
lo:
	hq = 1
	goto lp
N:
	dY = nM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aJ
hu:
	if base.F64_ge(u, float64(0)) == 0 {
		goto lq
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto N
	}
lq:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto cQ
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto cQ
	}
	hB = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
lr:
	dY = base.I64_extend_i32_u(hB) | -2212217395085312
	goto aJ
hv:
	nP = 9221120237041090560
	goto hw
cQ:
	uH = 0
	hz = Fn2516(m, uH, 4)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, _consts[67]))
	cP = hz + uI
	nQ = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = nQ
	*(*int32)(unsafe.Add(a, uint32(cP))) = base.F64_lt(u, float64(0))
	if uint64(nQ) < 4294967296 {
		goto ls
	}
	hA = 2
lt:
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = hA
	hB = hz
	goto lr
ls:
	hA = 1
	goto lt
O:
	dZ = nR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto aK
hx:
	if base.F64_ge(v, float64(0)) == 0 {
		goto lu
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto O
	}
lu:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto cR
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto cR
	}
	hE = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
lv:
	dZ = base.I64_extend_i32_u(hE) | -2212217395085312
	goto aK
hy:
	nU = 9221120237041090560
	goto hz
cR:
	uJ = 0
	hC = Fn2516(m, uJ, 4)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, _consts[67]))
	cQ = hC + uK
	nV = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = nV
	*(*int32)(unsafe.Add(a, uint32(cQ))) = base.F64_lt(v, float64(0))
	if uint64(nV) < 4294967296 {
		goto lw
	}
	hD = 2
lx:
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = hD
	hE = hC
	goto lv
lw:
	hD = 1
	goto lx
hB:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ly
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto hC
	}
ly:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto cS
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto cS
	}
	hH = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
lz:
	d0 = base.I64_extend_i32_u(hH) | -2212217395085312
	goto aL
hA:
	nW = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(nW) {
		goto lA
	}
	nX = nW
lB:
	d0 = nX
	goto aL
lA:
	nX = 9221120237041090560
	goto lB
cS:
	uL = 0
	hF = Fn2516(m, uL, 4)
	a = m.M
	uM = *(*int32)(unsafe.Add(a, _consts[67]))
	cR = hF + uM
	nY = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = nY
	*(*int32)(unsafe.Add(a, uint32(cR))) = base.F64_lt(j, float64(0))
	if uint64(nY) < 4294967296 {
		goto lC
	}
	hG = 2
lD:
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = hG
	hH = hF
	goto lz
lC:
	hG = 1
	goto lD
hE:
	if base.F64_ge(k, float64(0)) == 0 {
		goto lE
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto hF
	}
lE:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto cT
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto cT
	}
	hK = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
lF:
	d1 = base.I64_extend_i32_u(hK) | -2212217395085312
	goto aM
hD:
	nZ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(nZ) {
		goto lG
	}
	n0 = nZ
lH:
	d1 = n0
	goto aM
lG:
	n0 = 9221120237041090560
	goto lH
cT:
	uN = 0
	hI = Fn2516(m, uN, 4)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, _consts[67]))
	cS = hI + uO
	n1 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = n1
	*(*int32)(unsafe.Add(a, uint32(cS))) = base.F64_lt(k, float64(0))
	if uint64(n1) < 4294967296 {
		goto lI
	}
	hJ = 2
lJ:
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = hJ
	hK = hI
	goto lF
lI:
	hJ = 1
	goto lJ
hH:
	if base.F64_ge(l, float64(0)) == 0 {
		goto lK
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto hI
	}
lK:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto cU
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto cU
	}
	hN = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
lL:
	d2 = base.I64_extend_i32_u(hN) | -2212217395085312
	goto aN
hG:
	n2 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(n2) {
		goto lM
	}
	n3 = n2
lN:
	d2 = n3
	goto aN
lM:
	n3 = 9221120237041090560
	goto lN
cU:
	uP = 0
	hL = Fn2516(m, uP, 4)
	a = m.M
	uQ = *(*int32)(unsafe.Add(a, _consts[67]))
	cT = hL + uQ
	n4 = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = n4
	*(*int32)(unsafe.Add(a, uint32(cT))) = base.F64_lt(l, float64(0))
	if uint64(n4) < 4294967296 {
		goto lO
	}
	hM = 2
lP:
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = hM
	hN = hL
	goto lL
lO:
	hM = 1
	goto lP
P:
	d3 = n5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto aO
hJ:
	if base.F64_ge(w, float64(0)) == 0 {
		goto lQ
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto P
	}
lQ:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto cV
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto cV
	}
	hQ = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
lR:
	d3 = base.I64_extend_i32_u(hQ) | -2212217395085312
	goto aO
hK:
	n8 = 9221120237041090560
	goto hL
cV:
	uR = 0
	hO = Fn2516(m, uR, 4)
	a = m.M
	uS = *(*int32)(unsafe.Add(a, _consts[67]))
	cU = hO + uS
	n9 = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = n9
	*(*int32)(unsafe.Add(a, uint32(cU))) = base.F64_lt(w, float64(0))
	if uint64(n9) < 4294967296 {
		goto lS
	}
	hP = 2
lT:
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = hP
	hQ = hO
	goto lR
lS:
	hP = 1
	goto lT
hN:
	if base.F64_ge(n, float64(0)) == 0 {
		goto lU
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto hO
	}
lU:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto cW
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto cW
	}
	hT = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
lV:
	d4 = base.I64_extend_i32_u(hT) | -2212217395085312
	goto aP
hM:
	oa = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(oa) {
		goto lW
	}
	ob = oa
lX:
	d4 = ob
	goto aP
lW:
	ob = 9221120237041090560
	goto lX
cW:
	uT = 0
	hR = Fn2516(m, uT, 4)
	a = m.M
	uU = *(*int32)(unsafe.Add(a, _consts[67]))
	cV = hR + uU
	oc = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = oc
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.F64_lt(n, float64(0))
	if uint64(oc) < 4294967296 {
		goto lY
	}
	hS = 2
lZ:
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = hS
	hT = hR
	goto lV
lY:
	hS = 1
	goto lZ
hQ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto l0
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto hR
	}
l0:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto cX
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto cX
	}
	hW = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
l1:
	d5 = base.I64_extend_i32_u(hW) | -2212217395085312
	goto aQ
hP:
	od = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(od) {
		goto l2
	}
	oe = od
l3:
	d5 = oe
	goto aQ
l2:
	oe = 9221120237041090560
	goto l3
cX:
	uV = 0
	hU = Fn2516(m, uV, 4)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, _consts[67]))
	cW = hU + uW
	of = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = of
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.F64_lt(r, float64(0))
	if uint64(of) < 4294967296 {
		goto l4
	}
	hV = 2
l5:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = hV
	hW = hU
	goto l1
l4:
	hV = 1
	goto l5
hT:
	if base.F64_ge(s, float64(0)) == 0 {
		goto l6
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto hU
	}
l6:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto cY
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto cY
	}
	hZ = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
l7:
	d6 = base.I64_extend_i32_u(hZ) | -2212217395085312
	goto aR
hS:
	og = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(og) {
		goto l8
	}
	oh = og
l9:
	d6 = oh
	goto aR
l8:
	oh = 9221120237041090560
	goto l9
cY:
	uX = 0
	hX = Fn2516(m, uX, 4)
	a = m.M
	uY = *(*int32)(unsafe.Add(a, _consts[67]))
	cX = hX + uY
	oi = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = oi
	*(*int32)(unsafe.Add(a, uint32(cX))) = base.F64_lt(s, float64(0))
	if uint64(oi) < 4294967296 {
		goto ma
	}
	hY = 2
mb:
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = hY
	hZ = hX
	goto l7
ma:
	hY = 1
	goto mb
hW:
	if base.F64_ge(t, float64(0)) == 0 {
		goto mc
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto hX
	}
mc:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto cZ
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto cZ
	}
	h2 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
md:
	d7 = base.I64_extend_i32_u(h2) | -2212217395085312
	goto aS
hV:
	oj = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(oj) {
		goto me
	}
	ok = oj
mf:
	d7 = ok
	goto aS
me:
	ok = 9221120237041090560
	goto mf
cZ:
	uZ = 0
	h0 = Fn2516(m, uZ, 4)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, _consts[67]))
	cY = h0 + u0
	ol = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = ol
	*(*int32)(unsafe.Add(a, uint32(cY))) = base.F64_lt(t, float64(0))
	if uint64(ol) < 4294967296 {
		goto mg
	}
	h1 = 2
mh:
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = h1
	h2 = h0
	goto md
mg:
	h1 = 1
	goto mh
Q:
	d8 = om<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto aT
hY:
	if base.F64_ge(x, float64(0)) == 0 {
		goto mi
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto Q
	}
mi:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto c0
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto c0
	}
	h5 = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
mj:
	d8 = base.I64_extend_i32_u(h5) | -2212217395085312
	goto aT
hZ:
	op = 9221120237041090560
	goto h0
c0:
	u1 = 0
	h3 = Fn2516(m, u1, 4)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, _consts[67]))
	cZ = h3 + u2
	oq = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = oq
	*(*int32)(unsafe.Add(a, uint32(cZ))) = base.F64_lt(x, float64(0))
	if uint64(oq) < 4294967296 {
		goto mk
	}
	h4 = 2
ml:
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = h4
	h5 = h3
	goto mj
mk:
	h4 = 1
	goto ml
dN:
	u6 = Fn2538(m, h8, h7)
	a = m.M
	f = u6
	goto dO
o:
	bR = or<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto af
dP:
	if base.F64_ge(y, float64(0)) == 0 {
		goto mm
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto o
	}
mm:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto c1
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto c1
	}
	ic = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
mn:
	bR = base.I64_extend_i32_u(ic) | -2212217395085312
	goto af
dQ:
	ou = 9221120237041090560
	goto dR
c1:
	u7 = 0
	ia = Fn2516(m, u7, 4)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, _consts[67]))
	c1 = ia + u8
	ov = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = ov
	*(*int32)(unsafe.Add(a, uint32(c1))) = base.F64_lt(y, float64(0))
	if uint64(ov) < 4294967296 {
		goto mo
	}
	ib = 2
mp:
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = ib
	ic = ia
	goto mn
mo:
	ib = 1
	goto mp
dS:
	ow = -2243003720663040
	goto dT
p:
	bS = ox<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto ag
dU:
	if base.F64_ge(z, float64(0)) == 0 {
		goto mq
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto p
	}
mq:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto c2
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto c2
	}
	ii = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
mr:
	bS = base.I64_extend_i32_u(ii) | -2212217395085312
	goto ag
dV:
	oA = 9221120237041090560
	goto dW
c2:
	vb = 0
	ig = Fn2516(m, vb, 4)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, _consts[67]))
	c2 = ig + vc
	oB = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(c2)+8)) = oB
	*(*int32)(unsafe.Add(a, uint32(c2))) = base.F64_lt(z, float64(0))
	if uint64(oB) < 4294967296 {
		goto ms
	}
	ih = 2
mt:
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = ih
	ii = ig
	goto mr
ms:
	ih = 1
	goto mt
dX:
	oC = -2243003720663040
	goto dY
q:
	bT = oD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto ah
dZ:
	if base.F64_ge(A, float64(0)) == 0 {
		goto mu
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto q
	}
mu:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto c3
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto c3
	}
	in = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
mv:
	bT = base.I64_extend_i32_u(in) | -2212217395085312
	goto ah
d0:
	oG = 9221120237041090560
	goto d1
c3:
	ve = 0
	il = Fn2516(m, ve, 4)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, _consts[67]))
	c3 = il + vf
	oH = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = oH
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.F64_lt(A, float64(0))
	if uint64(oH) < 4294967296 {
		goto mw
	}
	im = 2
mx:
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = im
	in = il
	goto mv
mw:
	im = 1
	goto mx
d2:
	oI = -2243003720663040
	goto d3
r:
	bU = oJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto ai
d4:
	if base.F64_ge(B, float64(0)) == 0 {
		goto my
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto r
	}
my:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto c4
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto c4
	}
	is = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
mz:
	bU = base.I64_extend_i32_u(is) | -2212217395085312
	goto ai
d5:
	oM = 9221120237041090560
	goto d6
c4:
	vh = 0
	iq = Fn2516(m, vh, 4)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, _consts[67]))
	c4 = iq + vi
	oN = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = oN
	*(*int32)(unsafe.Add(a, uint32(c4))) = base.F64_lt(B, float64(0))
	if uint64(oN) < 4294967296 {
		goto mA
	}
	ir = 2
mB:
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = ir
	is = iq
	goto mz
mA:
	ir = 1
	goto mB
d7:
	oO = -2243003720663040
	goto d8
s:
	bV = oP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto aj
d9:
	if base.F64_ge(C, float64(0)) == 0 {
		goto mC
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto s
	}
mC:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto c5
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto c5
	}
	ix = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
mD:
	bV = base.I64_extend_i32_u(ix) | -2212217395085312
	goto aj
ea:
	oS = 9221120237041090560
	goto eb
c5:
	vk = 0
	iv = Fn2516(m, vk, 4)
	a = m.M
	vl = *(*int32)(unsafe.Add(a, _consts[67]))
	c5 = iv + vl
	oT = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = oT
	*(*int32)(unsafe.Add(a, uint32(c5))) = base.F64_lt(C, float64(0))
	if uint64(oT) < 4294967296 {
		goto mE
	}
	iw = 2
mF:
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = iw
	ix = iv
	goto mD
mE:
	iw = 1
	goto mF
ec:
	oU = -2243003720663040
	goto ed
t:
	bW = oV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto ak
ee:
	if base.F64_ge(D, float64(0)) == 0 {
		goto mG
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto t
	}
mG:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto c6
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto c6
	}
	iC = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
mH:
	bW = base.I64_extend_i32_u(iC) | -2212217395085312
	goto ak
ef:
	oY = 9221120237041090560
	goto eg
c6:
	vn = 0
	iA = Fn2516(m, vn, 4)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, _consts[67]))
	c6 = iA + vo
	oZ = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = oZ
	*(*int32)(unsafe.Add(a, uint32(c6))) = base.F64_lt(D, float64(0))
	if uint64(oZ) < 4294967296 {
		goto mI
	}
	iB = 2
mJ:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = iB
	iC = iA
	goto mH
mI:
	iB = 1
	goto mJ
eh:
	o0 = -2243003720663040
	goto ei
u:
	bX = o1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto al
ej:
	if base.F64_ge(E, float64(0)) == 0 {
		goto mK
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto u
	}
mK:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto c7
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto c7
	}
	iH = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
mL:
	bX = base.I64_extend_i32_u(iH) | -2212217395085312
	goto al
ek:
	o4 = 9221120237041090560
	goto el
c7:
	vq = 0
	iF = Fn2516(m, vq, 4)
	a = m.M
	vr = *(*int32)(unsafe.Add(a, _consts[67]))
	c7 = iF + vr
	o5 = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = o5
	*(*int32)(unsafe.Add(a, uint32(c7))) = base.F64_lt(E, float64(0))
	if uint64(o5) < 4294967296 {
		goto mM
	}
	iG = 2
mN:
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = iG
	iH = iF
	goto mL
mM:
	iG = 1
	goto mN
em:
	o6 = -2243003720663040
	goto en
v:
	bY = o7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto am
eo:
	if base.F64_ge(F, float64(0)) == 0 {
		goto mO
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto v
	}
mO:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto c8
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto c8
	}
	iM = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
mP:
	bY = base.I64_extend_i32_u(iM) | -2212217395085312
	goto am
ep:
	pa = 9221120237041090560
	goto eq
c8:
	vt = 0
	iK = Fn2516(m, vt, 4)
	a = m.M
	vu = *(*int32)(unsafe.Add(a, _consts[67]))
	c8 = iK + vu
	pb = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = pb
	*(*int32)(unsafe.Add(a, uint32(c8))) = base.F64_lt(F, float64(0))
	if uint64(pb) < 4294967296 {
		goto mQ
	}
	iL = 2
mR:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = iL
	iM = iK
	goto mP
mQ:
	iL = 1
	goto mR
er:
	pc = -2243003720663040
	goto es
w:
	bZ = pd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto an
et:
	if base.F64_ge(G, float64(0)) == 0 {
		goto mS
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto w
	}
mS:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto c9
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto c9
	}
	iR = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
mT:
	bZ = base.I64_extend_i32_u(iR) | -2212217395085312
	goto an
eu:
	pg = 9221120237041090560
	goto ev
c9:
	vw = 0
	iP = Fn2516(m, vw, 4)
	a = m.M
	vx = *(*int32)(unsafe.Add(a, _consts[67]))
	c9 = iP + vx
	ph = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = ph
	*(*int32)(unsafe.Add(a, uint32(c9))) = base.F64_lt(G, float64(0))
	if uint64(ph) < 4294967296 {
		goto mU
	}
	iQ = 2
mV:
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = iQ
	iR = iP
	goto mT
mU:
	iQ = 1
	goto mV
ew:
	pi = -2243003720663040
	goto ex
x:
	b0 = pj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto ao
ey:
	if base.F64_ge(H, float64(0)) == 0 {
		goto mW
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto x
	}
mW:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto da
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto da
	}
	iW = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
mX:
	b0 = base.I64_extend_i32_u(iW) | -2212217395085312
	goto ao
ez:
	pm = 9221120237041090560
	goto eA
da:
	vz = 0
	iU = Fn2516(m, vz, 4)
	a = m.M
	vA = *(*int32)(unsafe.Add(a, _consts[67]))
	da = iU + vA
	pn = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = pn
	*(*int32)(unsafe.Add(a, uint32(da))) = base.F64_lt(H, float64(0))
	if uint64(pn) < 4294967296 {
		goto mY
	}
	iV = 2
mZ:
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = iV
	iW = iU
	goto mX
mY:
	iV = 1
	goto mZ
eB:
	po = -2243003720663040
	goto eC
y:
	b1 = pp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto ap
eD:
	if base.F64_ge(I, float64(0)) == 0 {
		goto m0
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto y
	}
m0:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto db
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto db
	}
	i1 = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
m1:
	b1 = base.I64_extend_i32_u(i1) | -2212217395085312
	goto ap
eE:
	ps = 9221120237041090560
	goto eF
db:
	vC = 0
	iZ = Fn2516(m, vC, 4)
	a = m.M
	vD = *(*int32)(unsafe.Add(a, _consts[67]))
	db = iZ + vD
	pt = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = pt
	*(*int32)(unsafe.Add(a, uint32(db))) = base.F64_lt(I, float64(0))
	if uint64(pt) < 4294967296 {
		goto m2
	}
	i0 = 2
m3:
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = i0
	i1 = iZ
	goto m1
m2:
	i0 = 1
	goto m3
eG:
	pu = -2243003720663040
	goto eH
z:
	b2 = px<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto aq
eI:
	if base.F64_ge(J, float64(0)) == 0 {
		goto m4
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto z
	}
m4:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto dc
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto dc
	}
	i6 = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
m5:
	b2 = base.I64_extend_i32_u(i6) | -2212217395085312
	goto aq
eJ:
	pA = 9221120237041090560
	goto eK
dc:
	vF = 0
	i4 = Fn2516(m, vF, 4)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, _consts[67]))
	dc = i4 + vG
	pB = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = pB
	*(*int32)(unsafe.Add(a, uint32(dc))) = base.F64_lt(J, float64(0))
	if uint64(pB) < 4294967296 {
		goto m6
	}
	i5 = 2
m7:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = i5
	i6 = i4
	goto m5
m6:
	i5 = 1
	goto m7
eL:
	pC = -2243003720663040
	goto eM
A:
	b3 = pF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto ar
eN:
	if base.F64_ge(K, float64(0)) == 0 {
		goto m8
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto A
	}
m8:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto dd
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto dd
	}
	jb = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
m9:
	b3 = base.I64_extend_i32_u(jb) | -2212217395085312
	goto ar
eO:
	pI = 9221120237041090560
	goto eP
dd:
	vI = 0
	i9 = Fn2516(m, vI, 4)
	a = m.M
	vJ = *(*int32)(unsafe.Add(a, _consts[67]))
	dd = i9 + vJ
	pJ = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = pJ
	*(*int32)(unsafe.Add(a, uint32(dd))) = base.F64_lt(K, float64(0))
	if uint64(pJ) < 4294967296 {
		goto na
	}
	ja = 2
nb:
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = ja
	jb = i9
	goto m9
na:
	ja = 1
	goto nb
eQ:
	pK = -2243003720663040
	goto eR
B:
	b4 = pN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto as
eS:
	if base.F64_ge(L, float64(0)) == 0 {
		goto nc
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto B
	}
nc:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto de
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto de
	}
	jg = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
nd:
	b4 = base.I64_extend_i32_u(jg) | -2212217395085312
	goto as
eT:
	pQ = 9221120237041090560
	goto eU
de:
	vL = 0
	je = Fn2516(m, vL, 4)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, _consts[67]))
	de = je + vM
	pR = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = pR
	*(*int32)(unsafe.Add(a, uint32(de))) = base.F64_lt(L, float64(0))
	if uint64(pR) < 4294967296 {
		goto ne
	}
	jf = 2
nf:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = jf
	jg = je
	goto nd
ne:
	jf = 1
	goto nf
eV:
	pS = -2243003720663040
	goto eW
eZ:
	Fn2536(m, 42, 67584)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if 1 < uint64(pW+-1) {
		goto ng
	}
	rE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	rF = float64(0)
	dg = base.F64_gt(rE, rF) | base.F64_lt(rE, rF) ^ 1
df:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(dg)
	goto D
fD:
	if df&255 == 0 {
		goto D
	}
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = B6
	vT = Fn2522(m, b+2000)
	a = m.M
	if vT == 0 {
		goto D
	}
	goto av
ng:
	if base.B2i32(pW == 0) != 0 {
		dg = 1
		goto df
	}
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = B8
	vU = Fn2522(m, b+1984)
	a = m.M
	dg = base.B2i32(vU == 0)
	goto df
E:
	pX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = pX
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = b6
	pY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = pY
	Cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Cf
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pY
	Fn153(m, b+7312, l1, b+1952, b+1936, b+1920, b+1904)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	goto b
fE:
	if d9 == 0 {
		goto b
	}
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = Cb
	vV = Fn2522(m, b+1968)
	a = m.M
	if vV == 0 {
		goto b
	}
	goto E
	goto E
}
func Fn156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var C, dM, b, bc, bG, e, f, g, h, i, l, n, r, s, t, v int32
	var x, y, B, D, I, L, ad, ae, R, aS, aw, a3, bH, dN, dO, dP int32
	var dQ, j, dR, bI, bd, k, bJ, o, dS, bK, be, bL, p, bM, dT, c int32
	var dU, q, dV, bf, bN, u, dW, dX, dY, bO, dZ, bP, bQ, d0, d1, bR int32
	var d2, bS, bg, w, bT, d3, d4, d5, d6, d7, bU, d8, bV, d9, bW, ea int32
	var bX, bY, eb, ec, bh, ed, ee, bZ, bi, b0, z, ef, eg, eh, b1, bj int32
	var b2, aV, ax, ei, ej, ek, el, em, en, b3, eo, b4, ep, eq, er, es int32
	var et, eu, ev, F, ew, G, H, ex, ey, ez, b5, bk, J, b6, b7, eA int32
	var eB, b8, bl, b9, N, P, Q, eC, eD, eE, ay, az, eF, eG, eH, a7 int32
	var a4, a5, eI, bm, bn, ca, cb, eJ, cc, cd, ce, eK, eL, cf, bo, bp int32
	var a6, cg, eM, eN, ch, eO, ci, eP, cj, ck, af, S, T, U, V, W int32
	var X, Y, Z, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, aa, ar int32
	var ab, bq, eQ, eR, eS, eT, cl, eU, cm, cn, eV, eW, eX, eY, eZ, e0 int32
	var e1, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, as, at, aL, aM int32
	var aN, aO, A, au, aP, ac, aQ, aR, co, br, e2, e3, e4, e5, cp, e6 int32
	var cq, cr, e7, e8, e9, fa, fb, fc, cs, ct, bs, cu, cv, fd, bt, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB int32
	var av, aW, cw, bu, cx, aX, cy, bv, cz, cA, d, cB, fC, aT, cC, bw float64
	var cD, aY, cE, bx, cF, fD, fE, cG, cH, cI, aZ, cJ, by, cK, a0, cL float64
	var bz, cM, fF, fG, a1, cN, bA, cO, cP, a2, cQ, bB, cR, fH, fI, fJ float64
	var fK, bC, fL, aU, cS, bD, cT, cU, O, fM, fN, fO, K, bE, cV, fP float64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 float64
	var E, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, cW, cX, gd int64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, cY, gs, gt int64
	var gu, gv, gw, gx, gy, cZ, c0, gz, gA, gB, gC, c1, gD, gE, c2, gF int64
	var gG, gH, c3, gI, gJ, gK, c4, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var c5, c6, gU, gV, gW, gX, c7, c8, gY, gZ, g0, a8, c9, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, da, db, g9, ha, hb, hc, dc, dd, hd, he, de int64
	var df, dg, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, dh int64
	var hs, ht, hu, di, hv, dj, dk, dl, dm, dn, hw, hx, hy, hz, do, hA int64
	var dp, dq, dr, ds, dt, hB, hC, hD, hE, du, bF, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, dv, hP, hQ, dw, hR, hS, hT, hU, dx, hV, hW int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, h7, h8, h9, ia, ib, ic, id, ie, ig, dH, ih, ii, a9 int64
	var dI, ij, ba, dJ, ik, dK, bb, il, im, dL int64
	_, _, _, _ = eJ, eL, eM, eR
	C = 0
	dM = m.G0
	b = dM - 8320
	m.G0 = b
	bc = 33030144
	bG = -1
	e = C
	f = C
	g = C
	h = C
	i = C
	l = C
	n = C
	r = C
	s = C
	t = C
	v = C
	x = C
	y = C
	B = C
	D = C
	I = C
	L = C
	ad = C
	ae = C
	R = C
	av = float64(0)
	aS = C
	aw = C
	a3 = C
	bH = C
u:
	if bG == 1 {
		af = e
		S = f
		T = g
		U = h
		V = i
		W = l
		X = n
		Y = r
		Z = s
		ag = t
		ah = v
		ai = x
		aj = y
		ak = B
		al = D
		am = I
		an = L
		ao = ad
		ap = ae
		aq = R
		O = av
		aa = aS
		ar = aw
		ab = a3
		bq = bH
		goto e
	}
	if uint32(bc) <= uint32(b+1968) {
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dN-(b+1968)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = a3
	Fn936(m, b+1968)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
f:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = a3
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f2
	Fn2647(m, b+1952, b+1080, 88064, 1331360)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = a3
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f6
	Fn2647(m, b+1920, b+1064, 88048, 1331432)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	j = b + 1944
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if f7 != 1 {
		goto v
	}
	bI = b + 1936
w:
	aW = *(*float64)(unsafe.Add(a, uint32(bI)))
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	k = aw
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
y:
	o = b + 1928
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if ga != 1 {
		goto z
	}
	bK = b + 1920
A:
	aX = *(*float64)(unsafe.Add(a, uint32(bK)))
	if base.F64_lt(base.F64_abs(aX), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
	p = R
C:
	bM = bL | bJ
	cA = base.F64_convert_i32_s(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cA
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cW
	dT = *(*int32)(unsafe.Add(a, _consts[67]))
	c = dT + l1
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = uint8(dU)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = d
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1696)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cX
	cB = *(*float64)(unsafe.Add(a, uint32(c)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cB
	q = b + 1960
	if cX == cW {
		aT = cB
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ge
	Fn1034(m, b+1680, b+1016)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aT = fC
D:
	if base.F64_lt(base.F64_abs(aT), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
	u = L
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gp
	Fn140(m, b+1664, l1, b+1000, b+984, base.F64_convert_i32_s(bN|bM), b+968, b+952, b+936)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = d
	dX = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = uint8(dX)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	dY = 0
	bO = *(*int32)(unsafe.Add(a, _consts[72]))
	if bO == dY {
		goto g
	}
	if uint32(l1) < uint32(bO) {
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[73]))
	bP = int32(uint32(l1) >> 5)
	bQ = dZ + bP&134217472 + bP&224
	gq = *(*int64)(unsafe.Add(a, uint32(bQ)))
	gr = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	if gq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gr^-1) == 0 {
		goto g
	}
G:
	d0 = *(*int32)(unsafe.Add(a, _consts[74]))
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(l1)>>9)))) = uint8(d1)
g:
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cY == 1 {
		bS = l4
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	bR = b + 1648
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gt
	Fn1034(m, bR, b+920)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bS = bR
H:
	aY = *(*float64)(unsafe.Add(a, uint32(bS)))
	if base.F64_lt(base.F64_abs(aY), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	w = I
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d
	if cY != 1 {
		goto h
	}
	fD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(fD, base.F64_convert_i32_u(bT&335544064)) != 0 {
		goto h
	}
	gu = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if uint32(bc) <= uint32(b+4064) {
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d3-(b+4064)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	Fn936(m, b+4064)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gw
	Fn2647(m, b+4048, b+904, 87760, 1332584)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gy
	if gu != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	Fn2536(m, 42, 67584)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
	m.G0 = b + 8320
	return
c:
	goto L
a:
	fc = int32(m.ExcTag)
	im = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fc == 0 {
		goto M
	}
	m.ExcPending = 1
N:
	return
j:
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[101]))) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[99]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(au))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = K
	br = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bE = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = base.I64_extend_i32_u(br) & 255
	if uint32(co) < uint32((br+-1)&255) {
		goto O
	}
	cV = float64(0)
	if base.F64_gt(bE, cV)|base.F64_lt(bE, cV) == 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = K
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a9
	fX = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = fX
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn1726(m, b+1168, b+88, b+72)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = K
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ba
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dJ
	fY = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn1726(m, b+1136, b+56, b+40)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dK
	fZ = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fZ
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	il = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	Fn1726(m, b+1120, b+24, b+8)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto c
e:
	if bq != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ab
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hM
	Fn150(m, b+1232, l1, b+392, b+376, b+360)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
Q:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(ab))) = 37
	*(*int32)(unsafe.Add(a, _consts[182])) = eS + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = O
	fM = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(V))) = fM
	dv = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(dv)
	if uint32(base.I32_wrap_i64(dv)) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ab
	eT = 0
	cl = *(*int32)(unsafe.Add(a, _consts[72]))
	if cl == eT {
		goto d
	}
	if uint32(l1) < uint32(cl) {
		goto R
	}
	eU = *(*int32)(unsafe.Add(a, _consts[73]))
	cm = int32(uint32(l1) >> 5)
	cn = eU + cm&134217472 + cm&224
	hP = *(*int64)(unsafe.Add(a, uint32(cn)))
	hQ = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	if hP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hQ^-1) == 0 {
		goto d
	}
R:
	eV = *(*int32)(unsafe.Add(a, _consts[74]))
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(eV+int32(uint32(l1)>>9)))) = uint8(eW)
d:
	*(*int64)(unsafe.Add(a, uint32(aa))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = O
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*int64)(unsafe.Add(a, uint32(S))) = dw
	fN = *(*float64)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = fN
	if dw != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ab
	Fn2536(m, 42, 67584)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f9
	Fn1034(m, b+1712, b+1048)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bI = b + 1712
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		bd = 0
		goto T
	}
	cw = float64(4.294967296e+09)
	bu = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), cw)), aW)
	if base.F64_lt(bu, float64(0)) != 0 {
		goto U
	}
	cx = bu
V:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
T:
	k = bd
	bJ = bd
	goto y
U:
	cx = base.F64_add(bu, cw)
	goto V
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gc
	Fn1034(m, b+1696, b+1032)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bK = b + 1696
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aX)&9223372036854775807 {
		be = 0
		goto W
	}
	cy = float64(4.294967296e+09)
	bv = base.F64_copysign(base.F64_sub(aX, base.F64_mul(base.F64_trunc(base.F64_mul(aX, float64(2.3283064365386963e-10))), cy)), aX)
	if base.F64_lt(bv, float64(0)) != 0 {
		goto X
	}
	cz = bv
Y:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
W:
	bL = be
	p = be
	goto C
X:
	cz = base.F64_add(bv, cy)
	goto Y
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aT)&9223372036854775807 {
		bf = 0
		goto Z
	}
	cC = float64(4.294967296e+09)
	bw = base.F64_copysign(base.F64_sub(aT, base.F64_mul(base.F64_trunc(base.F64_mul(aT, float64(2.3283064365386963e-10))), cC)), aT)
	if base.F64_lt(bw, float64(0)) != 0 {
		goto aa
	}
	cD = bw
ab:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
Z:
	bN = bf
	u = bf
	goto F
aa:
	cD = base.F64_add(bw, cC)
	goto ab
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aY)&9223372036854775807 {
		bg = 0
		goto ac
	}
	cE = float64(4.294967296e+09)
	bx = base.F64_copysign(base.F64_sub(aY, base.F64_mul(base.F64_trunc(base.F64_mul(aY, float64(2.3283064365386963e-10))), cE)), aY)
	if base.F64_lt(bx, float64(0)) != 0 {
		goto ad
	}
	cF = bx
ae:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
ac:
	w = bg
	bT = bg
	goto J
ad:
	cF = base.F64_add(bx, cE)
	goto ae
m:
	*(*float64)(unsafe.Add(a, uint32(l5))) = cI
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c2
	gF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gH
	Fn2647(m, b+1616, b+856, 88032, 1332728)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c3
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gI
	if c3 != 1 {
		goto af
	}
	bZ = b + 1952
ag:
	aZ = *(*float64)(unsafe.Add(a, uint32(bZ)))
	if base.F64_lt(base.F64_abs(aZ), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
	z = D
ai:
	if bh&b0 != 0 {
		ax = B
		goto aj
	}
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if c4 != 9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gM
	Fn1132(m, b+1936, b+808)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
al:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if gR != 1 {
		goto am
	}
	b1 = b + 1936
an:
	a0 = *(*float64)(unsafe.Add(a, uint32(b1)))
	if base.F64_lt(base.F64_abs(a0), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
	aV = B
ap:
	if bh&b2 == 0 {
		goto aq
	}
	ax = aV
aj:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ei != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	Fn2536(m, 42, 67584)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	d9 = 0
	bW = *(*int32)(unsafe.Add(a, _consts[72]))
	if bW == d9 {
		goto o
	}
	if uint32(l1) < uint32(bW) {
		goto as
	}
	ea = *(*int32)(unsafe.Add(a, _consts[73]))
	bX = int32(uint32(l1) >> 5)
	bY = ea + bX&134217472 + bX&224
	gD = *(*int64)(unsafe.Add(a, uint32(bY)))
	gE = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	if gD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gE^-1) == 0 {
		goto o
	}
as:
	eb = *(*int32)(unsafe.Add(a, _consts[74]))
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(l1)>>9)))) = uint8(ec)
o:
	bh = bV
	cI = cH
	goto m
h:
	d8 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1664)) = uint8(d8)
	*(*int64)(unsafe.Add(a, uint32(c)+1656)) = 0
	bV = 10256
	cH = float64(10256)
	goto n
K:
	cZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cZ
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cZ
	Fn1564(m, b+4032, b+888, 87760, b+872, 1332656, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gC
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(c)+1656)) = fE
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(c)+1664)) = uint8(c1)
	bU = 10262
	cG = float64(10262)
	if 2 < uint32(base.I32_wrap_i64(c1)) {
		bV = bU
		cH = cG
		goto n
	}
	bh = bU
	cI = cG
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gK
	Fn1034(m, b+1600, b+840)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bZ = b + 1600
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aZ)&9223372036854775807 {
		bi = 0
		goto at
	}
	cJ = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(aZ, base.F64_mul(base.F64_trunc(base.F64_mul(aZ, float64(2.3283064365386963e-10))), cJ)), aZ)
	if base.F64_lt(by, float64(0)) != 0 {
		goto au
	}
	cK = by
av:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
at:
	b0 = bi
	z = bi
	goto ai
au:
	cK = base.F64_add(by, cJ)
	goto av
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = d
	ew = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3632)) = uint8(ew)
	*(*int64)(unsafe.Add(a, uint32(c)+3624)) = 0
	G = c + 3632
	H = c + 3624
	if base.I32_wrap_i64(dg) != 9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hg
	Fn1132(m, b+1424, b+568)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hi
ax:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if hn != 1 {
		goto ay
	}
	b5 = b + 1952
az:
	a1 = *(*float64)(unsafe.Add(a, uint32(b5)))
	if base.F64_lt(base.F64_abs(a1), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	J = v
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
aB:
	b7 = b6 & 13878
	if b7 != 0 {
		goto aC
	}
	cP = float64(0)
aD:
	*(*float64)(unsafe.Add(a, uint32(l5))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hr
	Fn2647(m, b+1376, b+536, 88032, 1333232)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dh
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hs
	if dh != 1 {
		goto aE
	}
	b8 = b + 1952
aF:
	a2 = *(*float64)(unsafe.Add(a, uint32(b8)))
	if base.F64_lt(base.F64_abs(a2), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
	N = t
aH:
	if b9&13878|b7 == 0 {
		aA = e
		aB = f
		aC = g
		aD = h
		aE = i
		aF = l
		aG = n
		aH = r
		aI = s
		aJ = N
		aK = J
		as = G
		at = H
		aL = F
		aM = z
		aN = w
		aO = u
		A = c
		au = q
		aP = p
		K = d
		ac = o
		aQ = k
		aR = j
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d
	di = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = di
	fH = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	P = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	Q = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = di
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hv
	Fn2647(m, b+1344, b+504, 67872, 1333304)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dk
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(l5))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(P))))
	fI = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dl
	if dl != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	Fn2536(m, 42, 67584)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto b
aq:
	es = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if es != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	Fn2536(m, 42, 67584)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gO
	Fn2647(m, b+1584, b+824, 32888, 1332800)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gQ
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gT
	Fn1034(m, b+1568, b+792)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b1 = b + 1568
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(a0)&9223372036854775807 {
		bj = 0
		goto aK
	}
	cL = float64(4.294967296e+09)
	bz = base.F64_copysign(base.F64_sub(a0, base.F64_mul(base.F64_trunc(base.F64_mul(a0, float64(2.3283064365386963e-10))), cL)), a0)
	if base.F64_lt(bz, float64(0)) != 0 {
		goto aL
	}
	cM = bz
aM:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
aK:
	b2 = bj
	aV = bj
	goto ap
aL:
	cM = base.F64_add(bz, cL)
	goto aM
ar:
	c5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c5
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c5
	Fn1564(m, b+1552, b+776, 90776, b+760, 1332872, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gX
	c7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c7
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c7
	Fn1564(m, b+1904, b+744, 90792, b+728, 1332944, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g0
	fF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[183]))
	b3 = Fn2516(m, em, 6)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[67]))
	b4 = b3 + eo
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b4))) = en + 657
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(b3)
	if uint32(bc) <= uint32(b+6144) {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ep-(b+6144)) < 131073 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	Fn936(m, b+6144)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
q:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = c9
	fG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c9
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g5
	Fn1722(m, b+1504, b+712, b+696, b+680, b+664)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g7
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	F = ax
	dg = g8
	goto p
aJ:
	da = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = da
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = da
	Fn1564(m, b+1488, b+648, 90776, b+632, 1333016, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hc
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dc
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dc
	Fn1564(m, b+1456, b+616, 90792, b+600, 1333088, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = de
	F = aV
	dg = c4
	goto p
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hk
	Fn2647(m, b+1408, b+584, 32888, 1333160)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hm
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hp
	Fn1034(m, b+1392, b+552)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b5 = b + 1392
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(a1)&9223372036854775807 {
		bk = 0
		goto aN
	}
	cN = float64(4.294967296e+09)
	bA = base.F64_copysign(base.F64_sub(a1, base.F64_mul(base.F64_trunc(base.F64_mul(a1, float64(2.3283064365386963e-10))), cN)), a1)
	if base.F64_lt(bA, float64(0)) != 0 {
		goto aO
	}
	cO = bA
aP:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
aN:
	J = bk
	b6 = bk
	goto aB
aO:
	cO = base.F64_add(bA, cN)
	goto aP
aC:
	cP = float64(1)
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hu
	Fn1034(m, b+1360, b+520)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b8 = b + 1360
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(a2)&9223372036854775807 {
		bl = 0
		goto aQ
	}
	cQ = float64(4.294967296e+09)
	bB = base.F64_copysign(base.F64_sub(a2, base.F64_mul(base.F64_trunc(base.F64_mul(a2, float64(2.3283064365386963e-10))), cQ)), a2)
	if base.F64_lt(bB, float64(0)) != 0 {
		goto aR
	}
	cR = bB
aS:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
aQ:
	b9 = bl
	N = bl
	goto aH
aR:
	cR = base.F64_add(bB, cQ)
	goto aS
aI:
	dm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dm
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dm
	Fn1564(m, b+1328, b+488, 67872, b+472, 1333376, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d
	do = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = do
	fJ = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	ay = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ay
	az = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = do
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hA
	Fn2647(m, b+1296, b+456, 72440, 1333448)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dq
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dp
	*(*int64)(unsafe.Add(a, uint32(l6))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(ay))))
	fK = *(*float64)(unsafe.Add(a, uint32(az)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dr
	if dr != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	Fn2536(m, 42, 67584)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto b
aT:
	ds = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ds
	dt = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ds
	Fn1564(m, b+1280, b+440, 72440, b+424, 1333520, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hE
	du = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bF
	bC = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(l7))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = bC
	a7 = l7 + 8
	a4 = c + 2544
	a5 = c + 2536
	if bF == 1 {
		aU = bC
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hG
	Fn1034(m, b+1248, b+408)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aU = fL
aU:
	if base.F64_lt(base.F64_abs(aU), float64(9.223372036854776e+18)) == 0 {
		goto aV
	}
	bn = e
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	cU = base.F64_convert_i32_s(ca | 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = cU
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(cb)
	*(*float64)(unsafe.Add(a, uint32(a5))) = cU
	eJ = 0
	cc = *(*int32)(unsafe.Add(a, _consts[182]))
	cd = cc + cb
	*(*int32)(unsafe.Add(a, _consts[182])) = cd
	ce = b + 1912
	eK = *(*int32)(unsafe.Add(a, _consts[188]))
	if cc < eK {
		ci = cd
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	eL = 0
	cf = *(*int32)(unsafe.Add(a, _consts[182]))
	bo = *(*int32)(unsafe.Add(a, _consts[188]))
	if cf <= bo {
		cg = bo
		goto aX
	}
	bp = bo
aY:
	if bp != 0 {
		goto aZ
	}
	a6 = 8
a0:
	if a6 < cf {
		bp = a6
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = a6
	cg = a6
aX:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[189]))
	ch = Fn932(m, eN, cg*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[189])) = ch
	if ch != 0 {
		goto a1
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aU)&9223372036854775807 {
		bm = 0
		goto a2
	}
	cS = float64(4.294967296e+09)
	bD = base.F64_copysign(base.F64_sub(aU, base.F64_mul(base.F64_trunc(base.F64_mul(aU, float64(2.3283064365386963e-10))), cS)), aU)
	if base.F64_lt(bD, float64(0)) != 0 {
		goto a3
	}
	cT = bD
a4:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
a2:
	bn = bm
	ca = bm
	goto aW
a3:
	cT = base.F64_add(bD, cS)
	goto a4
r:
	eP = *(*int32)(unsafe.Add(a, _consts[189]))
	cj = eP + ci*164 + -164
	ck = b + 1100
	if ck == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	af = bn
	S = ce
	T = a7
	U = a4
	V = a5
	W = ay
	X = az
	Y = P
	Z = Q
	ag = N
	ah = J
	ai = G
	aj = H
	ak = F
	al = z
	am = w
	an = u
	ao = c
	ap = q
	aq = p
	O = d
	aa = o
	ar = k
	ab = j
	bq = 0
	goto e
a1:
	eO = *(*int32)(unsafe.Add(a, _consts[182]))
	ci = eO
	goto r
aZ:
	a6 = bp << 1
	goto a0
a5:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	hN = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hN
	hO = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hO
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ab
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hU
	Fn1564(m, b+1888, b+344, 72440, b+328, 1345040, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = O
	fO = *(*float64)(unsafe.Add(a, uint32(Z)))
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dx
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = fO
	if dx != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ab
	Fn2536(m, 42, 67584)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ab
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hY
	Fn1564(m, b+1824, b+312, 67872, b+296, 1345112, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if bq == 0 {
		aA = af
		aB = S
		aC = T
		aD = U
		aE = V
		aF = W
		aG = X
		aH = Y
		aI = Z
		aJ = ag
		aK = ah
		as = ai
		at = aj
		aL = ak
		aM = al
		aN = am
		aO = an
		A = ao
		au = ap
		aP = aq
		K = O
		ac = aa
		aQ = ar
		aR = ab
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ab
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h0
	Fn2534(m, b+280)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = K
	h3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aR
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h6
	Fn2647(m, b+1216, b+248, 72712, 1350080)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = K
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1664)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dA
	fP = *(*float64)(unsafe.Add(a, uint32(A)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = fP
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dB
	fQ = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = fQ
	fR = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = fR
	fS = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = fS
	fT = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dE
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = fT
	fU = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dF
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = fU
	fV = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dG
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aR
	h7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dA
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dD
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	id = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	Fn157(m, b+1200, l1, b+232, b+216, b+200, b+184, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[54]))) = uint8(dH)
	*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[55]))) = fW
	if uint32(base.I32_wrap_i64(dH)) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aR
	e5 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[72]))
	if cp == e5 {
		goto s
	}
	if uint32(l1) < uint32(cp) {
		goto a7
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[73]))
	cq = int32(uint32(l1) >> 5)
	cr = e6 + cq&134217472 + cq&224
	ih = *(*int64)(unsafe.Add(a, uint32(cr)))
	ii = *(*int64)(unsafe.Add(a, uint32(cr)+16))
	if ih&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ii^-1) == 0 {
		goto s
	}
a7:
	e7 = *(*int32)(unsafe.Add(a, _consts[74]))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e7+int32(uint32(l1)>>9)))) = uint8(e8)
s:
	goto c
O:
	if br&255 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = aR
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h2
	e2 = Fn2522(m, b+264)
	a = m.M
	if e2 == 0 {
		goto l
	}
	goto k
M:
	cs = int32(im)
	m.G0 = b
	ct = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = b + 1100
	cv = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cv == 0 {
		goto t
	}
	if cu == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fd == cu {
		goto a8
	}
	bt = 0
a9:
	if bt != 0 {
		fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
		ff = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
		fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
		f0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
		fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
		fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
		fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
		fl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
		fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
		fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
		fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
		fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
		fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
		fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
		fs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
		ft = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
		fu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
		fv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
		fw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
		fx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
		fy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
		fz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
		fA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
		bG = bt
		e = fz
		f = fA
		g = fy
		h = fx
		i = fw
		l = fv
		n = fu
		r = ft
		s = fs
		t = fr
		v = fq
		x = fp
		y = fo
		B = fn
		D = fm
		I = fl
		L = fk
		ad = fj
		ae = fi
		R = fh
		av = f0
		aS = fg
		aw = ff
		a3 = fe
		bH = ct
		goto u
	}
	Fn21(m, bs, ct)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bt = cv
	goto a9
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var fg, b, fh, fi, am, fj, fk, d, bn, an, fl, fm, fn, bo, fo, fp int32
	var fq, bp, bq, br, Q, bs, fr, R, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, x, fC, fD, e, bt, ao, fE, fF, fG, bu, fH, fI, l, i int32
	var ap, bv, S, bw, fJ, bx, aq, by, T, bz, fK, bA, o, bB, U, bC int32
	var fL, bD, H, bE, bF, fM, fN, fO, fP, ar, as, at, fQ, fR, fS, fT int32
	var fU, V, fV, fW, fX, f, bG, au, fY, fZ, f0, bH, bI, bJ, bK, bL int32
	var av, W, f1, f2, f3, I, X, bM, f4, bN, f5, aw, bO, bP, f6, f7 int32
	var bQ, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, ax, ay, az, gj int32
	var bR, gk, gl, g, bS, aA, gm, gn, gp, bT, gq, gr, gs, gt, gu, gv int32
	var gw, bU, gx, gy, aB, aC, aD, gz, bV, bW, J, D, gA, p, bX, bY int32
	var gB, Y, gC, gD, gE, gF, gG, gH, bZ, gI, gJ, aE, aF, aG, gK, gL int32
	var b0, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, aH, aI, aJ, hb, hc, hd int32
	var aK, he, hf, hg, hh, hi, b1, hj, hk, aL, aM, aN, hl, hm, hn, b2 int32
	var b3, ho, hp, hq, hr, hs, b4, b5, ht, hu, hv, hw, b6, b7, hx, hy int32
	var hz, hA, hB, b8, b9, aO, Z, hC, hD, hE, hF, K, hG, ca, aa, cb int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, aP, aQ, aR, hT int32
	var hU, hV, hW, hX, hY, cc, cd, hZ, h0, ce, cf, ab, cg, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, ch, ci, io, aS, ip, iq, h, cj, aT, ir, is, it, ck int32
	var iu, L, E, iv, q, cl, cm, iw, ac, ix, cn, co, N, F, iy, r int32
	var cp, cq, iz, ad, iA, iB, iC, O, G, iD, s, cr, cs, iE, ae, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV int32
	var ct, cu, af, cv, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, jq, jr, P, js, jt, aU, aV, aW, ju, jv, jw, jx int32
	var c, cw, jy, jz, cx, y, cy, cz, jA, jB, jC, jD, jE, ag, jF, cA int64
	var aX, jG, jH, jI, jJ, jK, cB, cC, jL, jM, jN, jO, aY, jP, jQ, jR int64
	var jS, jT, aZ, jU, jV, jW, jX, jY, jZ, j0, a0, j1, j2, j3, j4, j5 int64
	var cD, cE, cF, j6, ah, j7, j8, cG, z, cH, cI, j9, ka, kb, kc, kd int64
	var ke, kf, cJ, a1, kg, kh, ki, kj, kk, cK, cL, kl, km, kn, ko, cM int64
	var cN, kp, kq, kr, ks, cO, cP, ai, kt, ku, kv, cQ, kw, kx, ky, kz int64
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int64
	var kQ, kR, cR, kS, kT, kU, kV, kW, kX, cS, kY, kZ, cT, A, cU, cV int64
	var k0, k1, k2, k3, k4, cW, cX, cY, cZ, c0, c1, c2, aj, c3, t, c4 int64
	var c5, c6, k5, c7, c8, k, k6, k7, k8, k9, c9, da, a2, a3, la, lb int64
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int64
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH int64
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, db, lS, lT, lU, dc, B int64
	var dd, de, lV, lW, lX, lY, lZ, l9, ma, mb, mc, md, me, mf, mg, u int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, df, dg, dh, di, mD, dj, mE, mF, mG, mH int64
	var mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, v, mT, mU, mV, mW int64
	var mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc int64
	var nd, ne, nf, ng, nh, ni, dk, dl, nj, nk, nl, nm, nn, no, np, nq int64
	var nr, ns, dm, dn, nt, nu, nv, nw, do, nx, ny, nz, nA, nB, dp, dq int64
	var nC, nD, nE, nF, nG, nH, nI, nJ, dr, ds, nK, nL, dt, du, nM, nN int64
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int64
	var dv, dw, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, a4, a5 int64
	var og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, w, os, ot, ou int64
	var ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK int64
	var oL, oM, oN, dx, dy, oO, oP, a6, oQ, dz, oR, oS, oT, oU, oV, oW int64
	var dA, oX, oY, oZ, dB, dC, dD, dE, o0, o1, a7, o2, dF, o3, o4, o5 int64
	var o6, o7, o8, dG, dH, dI, dJ, o9, pa, a8, pb, dK, pc, pd, pe, pf int64
	var pg, ph, pi, pj, dL, dM, pk, pl, pm, pn, po, pp, ak, dN, pq, pr int64
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int64
	var pI, pJ, dO, dP, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int64
	var pW, dQ, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa int64
	var qb, qc, qd, dR, dS, qe, qf, qg, qh, qi, qj, a9, qk, dT, ql, qm int64
	var qn, qo, qp, qq, dU, al, dV, qr, qs, qt, qu, qv, qw, dW, qx, qy int64
	var qz, qA, qB, dX, dY, qC, qD, qE, qF, qG, qH, dZ, d0, qI, qJ, qK int64
	var qL, qM, qN, d1, d2, qO, qP, d3, d4, qQ, qR, qS, qT, qU, qV, qW int64
	var qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, ba int64
	var rc, d5, rd, re, rf, rg, rh, ri, d6, C, d7, d8, rj, rk, rl, rm int64
	var rn, d9, ea, ro, rp, eb, rq, rr, rs, rt, ru, rv, rw, ec, ed, ee int64
	var ef, rx, eg, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK int64
	var eh, rL, rM, rN, rO, rP, rQ, rR, rS, rT, ei, ej, rU, rV, rW, rX int64
	var rY, rZ, ek, el, r0, r1, r2, r3, em, en, r4, r5, eo, ep, r6, r7 int64
	var r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn int64
	var so, sp, sq, sr, ss, st, su, sv, bb, sw, eq, sx, sy, sz, sA, sB int64
	var sC, er, es, et, eu, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN int64
	var sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3 int64
	var s4, s5, s6, s7, s8, s9, ta, ev, ew, tb, tc, ex, ey, td, te, tf int64
	var tg, ez, eA, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt int64
	var tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ int64
	var tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ int64
	var t0, t1, t2, eB, eC int64
	var t3, t4, eD, t5, t6, eE, eF, bc, eG, eH, eI, t7, eJ, eK, t8, eL float64
	var eM, eN, t9, ua, bd, ub, j, eO, be, eP, bf, bg, eQ, bh, bi, eR float64
	var eS, uc, eT, eU, ud, eV, eW, eX, eY, eZ, ue, uf, e0, n, ug, uh float64
	var ui, e1, bj, uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu, e2 float64
	var e3, uv, e4, e5, e6, e7, e8, e9, uw, ux, fa, fb, bk, fc, uy, uz float64
	var fd, fe, uA, uB, bl, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM float64
	var uN, uO, uP, bm, ff, uQ, uR, uS float64
	_ = fV
	fg = m.G0
	b = fg - 7168
	m.G0 = b
	if 33030144 <= uint32(b+5056) {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fh-(b+5056)) < 131073 {
		goto J
	}
	Fn936(m, b+5056)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
J:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	cw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	am = base.I32_wrap_i64(cw)
	if am != 33 {
		goto az
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = jz
	fj = 0
	fk = m.G0
	d = fk - 48
	m.G0 = d
	bn = *(*int32)(unsafe.Add(a, _consts[67]))
	t3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	an = bn + base.I32_trunc_sat_f64_u(t3)
	fl = *(*int32)(unsafe.Add(a, uint32(an)))
	if fl == fj {
		goto aA
	}
	fm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if fm != 0 {
		goto aB
	}
aA:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cx
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cx
j:
	cz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cz
	jA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jA
	bo = base.I32_wrap_i64(cz)
	if bo == 33 {
		goto aC
	}
	if bo != 6 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4665131079630323712
K:
	m.G0 = d + 48
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = jE
	fo = Fn2628(m, b+4272, 7664, 6)
	a = m.M
	eD = base.F64_convert_i32_s(fo)
aE:
	ag = cw & 4294967295
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eD
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = jF
	cA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cA
	t5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if base.F64_eq(t5, float64(0)) != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 2
	t6 = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(base.B2i32(ag != 7) | base.B2i32(base.I32_trunc_sat_f64_u(t6) != 0))
aF:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aX
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jG
	if 1 < uint64(aX+-1) {
		goto aG
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto L
	}
o:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aY
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jP
	if 1 < uint64(aY+-1) {
		goto aH
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) == 1 {
		goto M
	}
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aZ
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jU
	if 1 < uint64(aZ+-1) {
		goto aI
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	eK = float64(0)
	if base.F64_gt(eJ, eK)|base.F64_lt(eJ, eK) == 1 {
		goto N
	}
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = j1
	if 1 < uint64(a0+-1) {
		goto aJ
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) == 1 {
		goto O
	}
	ah = ag
r:
	x = base.I32_wrap_i64(ah)
	if x != 33 {
		goto aK
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = j8
	fC = 0
	fD = m.G0
	e = fD - 48
	m.G0 = e
	bt = *(*int32)(unsafe.Add(a, _consts[67]))
	t9 = *(*float64)(unsafe.Add(a, uint32(b+4064)))
	ao = bt + base.I32_trunc_sat_f64_u(t9)
	fE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if fE == fC {
		goto aL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if fF != 0 {
		goto aM
	}
aL:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cG
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cG
k:
	cI = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cI
	j9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j9
	bu = base.I32_wrap_i64(cI)
	if bu == 33 {
		goto aN
	}
	if bu != 6 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4665131079630323712
P:
	m.G0 = e + 48
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = kd
	fH = Fn2628(m, b+4048, 7664, 6)
	a = m.M
	bd = base.F64_convert_i32_s(fH)
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bd
	if base.F64_eq(bd, float64(0)) != 0 {
		goto s
	}
	if x != 7 {
		goto aQ
	}
	ub = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(ub) == 0 {
		goto s
	}
aQ:
	ke = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = kf
	Fn2647(m, b+5024, b+4032, 68264, 1112408)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	j = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = j
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	i = l + l2
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	eO = base.F64_convert_i32_u(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = eO
	cJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cJ
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = a1
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = kg
	bv = l + ap
	be = *(*float64)(unsafe.Add(a, uint32(bv)+2520))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.I64_extend_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = be
	eP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if a1 != 1 {
		goto aR
	}
	if S != 1 {
		goto t
	}
	if base.F64_eq(eP, be) != 0 {
		goto u
	}
t:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = base.F64_convert_i32_u(bx)
	aq = bx
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bf
	cK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cK
	by = l + aq
	bg = *(*float64)(unsafe.Add(a, uint32(by)+248))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(by)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.I64_extend_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = bg
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if cL != 1 {
		goto aT
	}
	if T != 1 {
		goto v
	}
	if base.F64_eq(eQ, bg) != 0 {
		goto w
	}
v:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = base.F64_convert_i32_u(bA)
	o = bA
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bh
	cM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cM
	bB = l + o
	bi = *(*float64)(unsafe.Add(a, uint32(bB)+344))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.I64_extend_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = bi
	eR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if cN != 1 {
		goto aV
	}
	if U != 1 {
		H = o
		goto x
	}
	if base.F64_eq(eR, bi) != 0 {
		aK = o
		goto y
	}
	H = o
x:
	eS = base.F64_convert_i32_u(H)
	bE = H
aW:
	cO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eS
	bF = l + bE
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+944)))
	uc = *(*float64)(unsafe.Add(a, uint32(bF)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uc
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ai
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kv
	Fn1715(m, b+4640, b+1616, b+1600, b+1584)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(cQ+-1) {
		goto aX
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) == 1 {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j
	fQ = *(*int32)(unsafe.Add(a, uint32(i)))
	kQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kR
	Fn569(m, b+4608, fQ, b+1456)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if 1 < uint64(cR+-1) {
		goto aY
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) == 1 {
		goto S
	}
T:
	lQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lR
	Fn2647(m, b+7152, b+928, 31320, 1133504)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = db
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lS
	bR = base.I32_wrap_i64(db)
	if bR != 33 {
		goto aZ
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lU
	gk = 0
	gl = m.G0
	g = gl - 48
	m.G0 = g
	bS = *(*int32)(unsafe.Add(a, _consts[67]))
	uh = *(*float64)(unsafe.Add(a, uint32(b+912)))
	aA = bS + base.I32_trunc_sat_f64_u(uh)
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gm == gk {
		goto a0
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if gn != 0 {
		goto a1
	}
a0:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dc
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dc
l:
	de = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = de
	lV = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = lV
	bT = base.I32_wrap_i64(de)
	if bT == 33 {
		goto a2
	}
	if bT != 6 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 4665131079630323712
U:
	m.G0 = g + 48
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lZ
	gq = Fn2628(m, b+896, 7648, 8)
	a = m.M
	bj = base.F64_convert_i32_s(gq)
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bj
	if base.F64_eq(bj, float64(0)) != 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = j
	l9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = mc
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	md = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = me
	Fn322(m, b+7152, gr, b+624)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = mg
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[183]))
	gv = Fn2516(m, gt, 6)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, _consts[67]))
	bU = gv + gw
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bU))) = gu + 366
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mq
	Fn407(m, b+7152, b+608, l2, b+592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ms
	gy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gy == 0 {
		goto a6
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mw
	aB = b + 496
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC < 6 {
		goto V
	}
	if aC&2147483519 == 67 {
		goto V
	}
	uj = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(aC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(uj) != 0) != 0 {
		aD = aB
		goto a7
	}
V:
	aD = b + 480
a7:
	mx = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = my
b:
	m.G0 = b + 7168
	return
a:
	return
az:
	eD = base.F64_convert_i32_u(base.B2i32(2 < uint32(am&-5)) & base.B2i32(am&-129 != 67))
	goto aE
aB:
	fn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	y = *(*int64)(unsafe.Add(a, uint32(bn+fn)))
	if y == 0 {
		cy = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cy
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cy
		goto j
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
		goto j
	}
	if y&4398046511104 != 0 {
		Fn2517(m, d+32, y)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto j
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4665148671816368128
	goto K
aC:
	jB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = jC
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 195
	t4 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(t4))
	goto K
L:
	jJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = jK
	Fn2647(m, b+4992, b+4240, 68472, 1111976)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_u(l2)
	bp = *(*int32)(unsafe.Add(a, _consts[67]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(bq)
	cB = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cB
	br = bp + bq
	bc = *(*float64)(unsafe.Add(a, uint32(br)+136))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(br)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.I64_extend_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = bc
	eG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if cC != 1 {
		goto a8
	}
	R = base.B2i32(Q == 1) & base.F64_eq(eG, bc)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_s(R)
	goto o
aG:
	if aX == 0 {
		goto o
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = jI
	fp = Fn2522(m, b+4256)
	a = m.M
	if fp == 0 {
		goto o
	}
	goto L
a8:
	bs = base.I32_wrap_i64(cC)
	if bs&-129 != 67 {
		goto a9
	}
	if Q&127 == 67 {
		jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = jL
		jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = jM
		jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = jN
		jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = jO
		fr = Fn2629(m, b+4224, b+4208)
		a = m.M
		R = fr
		goto z
	}
a9:
	if bs != Q {
		R = 0
		goto z
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(eG) == base.I32_trunc_sat_f64_u(bc))
	goto z
M:
	jS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = jT
	Fn2647(m, b+4976, b+4176, 68320, 1112048)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 2
	fu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	t7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(base.B2i32(fu == 7) & base.B2i32(base.I32_trunc_sat_f64_u(t7) == 0))
	goto p
aH:
	if aY == 0 {
		goto p
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = jR
	fs = Fn2522(m, b+4192)
	a = m.M
	if fs == 0 {
		goto p
	}
	goto M
N:
	jX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = jY
	Fn2647(m, b+4960, b+4144, 67568, 1112120)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = j0
	Fn2647(m, b+4944, b+4128, 68464, 1112192)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 2
	fy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	t8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if fy|base.I32_trunc_sat_f64_u(t8) != 0 {
		goto ba
	}
	eL = float64(1)
bb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eL
	goto q
aI:
	if aZ == 0 {
		goto q
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = jW
	fv = Fn2522(m, b+4160)
	a = m.M
	if fv == 0 {
		goto q
	}
	goto N
ba:
	eL = float64(0)
	goto bb
O:
	j4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = j5
	Fn2647(m, b+7152, b+4096, 67568, 1112264)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cD
	Fn2647(m, b+4928, b+4080, 69512, 1112336)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = cF
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = j6
	ah = cF & 4294967295
	goto r
aJ:
	if a0 == 0 {
		ah = ag
		goto r
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = j3
	fz = Fn2522(m, b+4112)
	a = m.M
	if fz == 0 {
		ah = ag
		goto r
	}
	goto O
aK:
	bd = base.F64_convert_i32_u(base.B2i32(2 < uint32(x&-5)) & base.B2i32(x&-129 != 67))
	goto aP
aM:
	fG = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	z = *(*int64)(unsafe.Add(a, uint32(bt+fG)))
	if z == 0 {
		cH = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cH
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cH
		goto k
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = z
		goto k
	}
	if z&4398046511104 != 0 {
		Fn2517(m, e+32, z)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto k
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4665148671816368128
	goto P
aN:
	ka = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = kb
	Fn1316(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 195
	ua = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ua))
	goto P
u:
	qe = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = qf
	Fn2647(m, b+5008, b+3984, 68320, 1112480)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qh
bc:
	hX = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if hX != 7 {
		goto bd
	}
	ux = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(ux) == 0 {
		goto W
	}
bd:
	qi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = qj
	Fn2647(m, b+7152, b+3968, 68320, 1112552)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a9
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = qk
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	fb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if a9 != 1 {
		goto be
	}
	if dT != 1 {
		goto e
	}
	if base.F64_ne(fb, fa) != 0 {
		goto e
	}
X:
	qp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = qq
	Fn2647(m, b+7152, b+3920, 68472, 1112624)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dU
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_u(ce)
	dV = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dV
	cf = l + ce
	bk = *(*float64)(unsafe.Add(a, uint32(cf)+136))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.I64_extend_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = bk
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if al != 1 {
		goto bf
	}
	if ab != 1 {
		goto f
	}
	if base.F64_ne(fc, bk) != 0 {
		goto f
	}
Y:
	qv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = qw
	Fn2647(m, b+7152, b+3872, 87808, 1112696)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dW
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qx
	if dW != 1 {
		goto d
	}
	uy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if base.F64_ne(uy, float64(7)) != 0 {
		goto d
	}
	qy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = qB
	Fn2647(m, b+7152, b+3856, 87832, 1113128)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dY
	qC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dX
	Fn401(m, b+7152, l2, b+3840, b+3824)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qH
	Fn2647(m, b+7152, b+3808, 67568, 1118240)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dZ
	Fn2647(m, b+4880, b+3792, 69512, 1118312)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	qI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = qJ
	h7 = *(*int32)(unsafe.Add(a, uint32(i)))
	qK = *(*int64)(unsafe.Add(a, uint32(l6)))
	qL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = qK
	Fn108(m, b+7104, h7, b+3776, b+3760)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	if h9 == 0 {
		goto bg
	}
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = d1
	d2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = d2
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d2
	Fn1564(m, b+7152, b+3744, 30944, b+3728, 1118096, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = d3
	d4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d4
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = qR
	Fn1564(m, b+7152, b+3712, 87832, b+3696, 1118168, 1)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = qV
	Fn2647(m, b+7152, b+3680, 67568, 1118384)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = qX
	Fn2647(m, b+7136, b+3664, 68464, 1118456)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	qY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = qZ
	ie = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if ie != 0 {
		goto Z
	}
	uz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	if base.I32_trunc_sat_f64_u(uz) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = 0
Z:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if ig == 0 {
		goto bh
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = q3
	Fn1564(m, b+7120, b+3648, 68464, b+3632, 1118528, 1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if ii == 0 {
		goto bi
	}
	q4 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = q7
	Fn1564(m, b+7152, b+3616, 4488, b+3600, 1118600, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = q9
	P = l5
A:
	tJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(P))) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = tM
	Fn384(m, b+7152, l2, b+2496)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tO
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jt == 0 {
		goto bj
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = tS
	aU = b + 2480
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aV < 6 {
		goto aa
	}
	if aV&2147483519 == 67 {
		goto aa
	}
	uS = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(aV != 7)|base.B2i32(base.I32_trunc_sat_f64_u(uS) != 0) != 0 {
		aW = aU
		goto bk
	}
aa:
	aW = b + 2464
bk:
	tT = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tU
	goto b
w:
	oM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = oN
	Fn2647(m, b+7152, b+2416, 68320, 1123136)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dx
bl:
	hm = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if hm != 7 {
		goto bm
	}
	uu = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(uu) == 0 {
		goto ab
	}
bm:
	oO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = oP
	Fn2647(m, b+7152, b+2400, 68320, 1123208)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a6
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oQ
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if a6 != 1 {
		goto bn
	}
	if dz != 1 {
		goto g
	}
	if base.F64_ne(e3, e2) != 0 {
		goto g
	}
ac:
	oV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = oW
	Fn2647(m, b+7152, b+2352, 87808, 1123280)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dA
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = oX
	if dA != 1 {
		goto c
	}
	uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if base.F64_ne(uv, float64(4)) != 0 {
		goto c
	}
	oY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = oZ
	Fn2647(m, b+7152, b+2336, 87880, 1123352)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dB
	Fn2647(m, b+7152, b+2320, 72712, 1123424)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dD
	o0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = o1
	Fn2647(m, b+7152, b+2304, 72712, 1123496)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = a7
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o2
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if dF != 1 {
		goto bo
	}
	if a7 != 1 {
		goto c
	}
	if base.F64_ne(e4, e5) != 0 {
		goto c
	}
ad:
	o7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = o8
	Fn2647(m, b+7152, b+2256, 87880, 1123568)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dG
	Fn2647(m, b+7152, b+2240, 72736, 1123640)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dI
	o9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = pa
	Fn2647(m, b+7152, b+2224, 72736, 1123712)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = a8
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pb
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if dK != 1 {
		goto bp
	}
	if a8 != 1 {
		goto c
	}
	if base.F64_ne(e6, e7) != 0 {
		goto c
	}
ae:
	pg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pj
	Fn2647(m, b+7152, b+2176, 87832, 1123784)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dM
	pk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dL
	Fn401(m, b+7152, l2, b+2160, b+2144)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = pp
	Fn2647(m, b+7152, b+2128, 69512, 1123856)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ak
	if 1 < uint64(ak+-1) {
		goto bq
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) != 1 {
		goto B
	}
af:
	ps = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = pv
	Fn115(m, l8, l2, b+2096, b+2080)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if hI == 0 {
		goto br
	}
	pw = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = pz
	Fn1564(m, b+7152, b+2064, 4488, b+2048, 1123928, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pB
bs:
	pW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = pW
	dQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dQ
	pX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pX
	Fn384(m, b+7152, l2, b+1856)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pZ
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hS == 0 {
		goto bt
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = p3
	aP = b + 1840
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ < 6 {
		goto ag
	}
	if aQ&2147483519 == 67 {
		goto ag
	}
	uw = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(uw) != 0) != 0 {
		aR = aP
		goto bu
	}
ag:
	aR = b + 1824
bu:
	p4 = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p5
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = j
	oo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = op
	Fn113(m, b+7152, aK, b+1776)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = or
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[183]))
	hh = Fn2516(m, hf, 6)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, _consts[67]))
	b1 = hh + hi
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b1))) = hg + 366
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = w
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = oB
	Fn407(m, b+7152, b+1760, l2, b+1744, b+1728, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = oD
	hk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hk == 0 {
		goto bv
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oH
	aL = b + 1648
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM < 6 {
		goto ah
	}
	if aM&2147483519 == 67 {
		goto ah
	}
	ut = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(aM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ut) != 0) != 0 {
		aN = aL
		goto bw
	}
ah:
	aN = b + 1632
bw:
	oI = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oJ
	goto b
s:
	if x&-129 != 67 {
		goto bx
	}
	nh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ni
	b0 = 0
	gM = Fn2628(m, b+464, b0, b0)
	a = m.M
	if gM != 0 {
		goto ai
	}
	if (x|128)&255 == 195 {
		goto aj
	}
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = dk
	dl = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = dl
	nj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	nk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nj
	Fn1160(m, b+7152, b+416, b+400)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nm
by:
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = dm
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dm
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nu
	Fn1201(m, l7, b+384, b+368)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if gQ != 7 {
		goto bz
	}
	uq = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(uq) == 0 {
		goto C
	}
bz:
	nv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nw
	Fn2647(m, b+7152, b+352, 87808, 1133648)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = do
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nx
	if do != 1 {
		goto C
	}
	ur = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.F64_ne(ur, float64(6)) != 0 {
		goto C
	}
	ny = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nB
	Fn2647(m, b+7152, b+336, 87832, 1133720)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dq
	nC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dp
	Fn401(m, b+7152, l2, b+320, b+304)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = nF
	gU = *(*int32)(unsafe.Add(a, _consts[67]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU+l2)))
	nG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nJ
	Fn108(m, b+7104, gV, b+288, b+272)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	if gX == 0 {
		goto bA
	}
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = dr
	ds = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = ds
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds
	Fn1564(m, b+7152, b+256, 30944, b+240, 1118096, 1)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = dt
	du = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = du
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nN
	Fn1564(m, b+7152, b+224, 87832, b+208, 1118168, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = nP
	g0 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if g0 == 0 {
		goto bB
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nT
	Fn1564(m, b+7152, b+192, 4488, b+176, 1133792, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = nV
bC:
	a4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	Fn384(m, b+5040, l2, b+32)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
bD:
	ha = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ha == 0 {
		goto bE
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oj
	aH = b + 16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI < 6 {
		goto ak
	}
	if aI&2147483519 == 67 {
		goto ak
	}
	us = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(aI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(us) != 0) != 0 {
		aJ = aH
		goto bF
	}
ak:
	aJ = b
bF:
	ok = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ol
	goto b
aR:
	bw = base.I32_wrap_i64(a1)
	if bw&-129 != 67 {
		goto bG
	}
	if S&127 == 67 {
		goto bH
	}
bG:
	if bw != S {
		bf = eO
		aq = ap
		goto aS
	}
	if base.I32_trunc_sat_f64_u(eP) != base.I32_trunc_sat_f64_u(be) {
		goto t
	}
	goto u
bH:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = kk
	fJ = Fn2629(m, b+4016, b+4000)
	a = m.M
	if fJ != 0 {
		goto u
	}
	goto t
aT:
	bz = base.I32_wrap_i64(cL)
	if bz&-129 != 67 {
		goto bI
	}
	if T&127 == 67 {
		goto bJ
	}
bI:
	if bz != T {
		bh = bf
		o = aq
		goto aU
	}
	if base.I32_trunc_sat_f64_u(eQ) != base.I32_trunc_sat_f64_u(bg) {
		goto v
	}
	goto w
bJ:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ko
	fK = Fn2629(m, b+2448, b+2432)
	a = m.M
	if fK != 0 {
		goto w
	}
	goto v
aV:
	bC = base.I32_wrap_i64(cN)
	if bC&-129 != 67 {
		goto bK
	}
	if U&127 == 67 {
		goto bL
	}
bK:
	if bC != U {
		eS = bh
		bE = o
		goto aW
	}
	if base.I32_trunc_sat_f64_u(eR) != base.I32_trunc_sat_f64_u(bi) {
		H = o
		goto x
	}
	aK = o
	goto y
bL:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ks
	fL = Fn2629(m, b+1808, b+1792)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if fL != 0 {
		aK = bD
		goto y
	}
	H = bD
	goto x
Q:
	ky = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kF
	Fn537(m, b+7152, l2, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = kH
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fP == 0 {
		goto bM
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kL
	ar = b + 1488
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if as < 6 {
		goto al
	}
	if as&2147483519 == 67 {
		goto al
	}
	ud = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.B2i32(as != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ud) != 0) != 0 {
		at = ar
		goto bN
	}
al:
	at = b + 1472
bN:
	kM = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kN
	goto b
aX:
	if cQ == 0 {
		goto R
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kx
	fN = Fn2522(m, b+1568)
	a = m.M
	if fN == 0 {
		goto R
	}
	goto Q
bM:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kP
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = j
	fT = *(*int32)(unsafe.Add(a, uint32(i)))
	kU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kV
	Fn569(m, b+4896, fT, b+1424)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if V == 33 {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	fV = base.B2i32(V != 6)
	if V != 6 {
		goto bP
	}
	eX = float64(0)
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eX
	if V != 6 {
		goto am
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kX
	Fn1540(m, b+4432, b+1408)
	a = m.M
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if 1 < uint64(cS+-1) {
		goto bR
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) == 1 {
		goto an
	}
ao:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lt
	Fn1726(m, b+7152, b+1312, b+1296)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = lv
bS:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lx
bT:
	ly = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lF
	Fn539(m, b+7152, l2, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lH
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gi == 0 {
		goto bU
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lL
	ax = b + 1120
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if ay < 6 {
		goto ap
	}
	if ay&2147483519 == 67 {
		goto ap
	}
	ug = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.B2i32(ay != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ug) != 0) != 0 {
		az = ax
		goto bV
	}
ap:
	az = b + 1104
bV:
	lM = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lN
	goto b
aY:
	if cR == 0 {
		goto T
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kT
	fS = Fn2522(m, b+1440)
	a = m.M
	if fS == 0 {
		goto T
	}
	goto S
bW:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lh
	Fn2647(m, b+4784, b+1248, 67064, 1468808)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ln
	Fn1715(m, b+7152, b+1232, b+1216, b+1200)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lp
	goto bT
an:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c9
	Fn2647(m, b+7152, b+1376, 67064, 1132280)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a2
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a2
	lc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ld
	Fn1715(m, b+7152, b+1360, b+1344, b+1328)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = lf
	goto bS
bR:
	if cS == 0 {
		goto ao
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k9
	gb = Fn2522(m, b+1392)
	a = m.M
	if gb == 0 {
		goto ao
	}
	goto an
am:
	bJ = 72
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[91]))))
	av = bK * 12
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[92])))
	f1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[93])))
	if uint32(f1) <= uint32(W) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[92]))) = W + bL
	f2 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(f2+int32(uint32(W)>>4)))) = uint8(bJ)
	I = W
bY:
	X = l + I
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	cW = 4639481672377565184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = cW
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cW
	bM = b + 1088
	n = *(*float64)(unsafe.Add(a, uint32(bM)))
	cY = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	cZ = cY + -1
	if 3 < uint64(cZ) {
		goto D
	}
	switch base.I32_wrap_i64(cZ) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto bZ
	}
	c0 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(c0) {
		goto b0
	}
	c1 = c0
b1:
	aj = c1
aq:
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[67]))
	bQ = f7 + I
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	if aj == 0 {
		goto b2
	}
	c3 = aj
b3:
	*(*int64)(unsafe.Add(a, uint32(bQ+f6)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = t
	c4 = 4639481672377565184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = c4
	c5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_convert_i32_u(I)
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k5
	Fn830(m, b+7152, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c8
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
	Fn1017(m, b+4496, b+1008, b+992, b+976, b+960)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k7
	Fn2534(m, b+944)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kZ
	fW = 0
	fX = m.G0
	f = fX - 48
	m.G0 = f
	bG = *(*int32)(unsafe.Add(a, _consts[67]))
	ue = *(*float64)(unsafe.Add(a, uint32(b+1280)))
	au = bG + base.I32_trunc_sat_f64_u(ue)
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	if fY == fW {
		goto b4
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if fZ != 0 {
		goto b5
	}
b4:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cT
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cT
m:
	cV = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cV
	k0 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k0
	bH = base.I32_wrap_i64(cV)
	if bH == 33 {
		goto b6
	}
	if bH != 6 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 4665131079630323712
ar:
	m.G0 = f + 48
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k4
	bI = Fn2628(m, b+1264, 7648, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 2
	if bI != 0 {
		goto b8
	}
	e0 = float64(1)
b9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e0
	if bI != 0 {
		goto bW
	}
	goto am
bP:
	eX = float64(1)
	goto bQ
b5:
	f0 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	A = *(*int64)(unsafe.Add(a, uint32(bG+f0)))
	if A == 0 {
		cU = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cU
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cU
		goto m
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = A
		goto m
	}
	if A&4398046511104 != 0 {
		Fn2517(m, f+32, A)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto m
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 4665148671816368128
	goto ar
b6:
	k1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k2
	Fn1316(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 195
	uf = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(uf))
	goto ar
b8:
	e0 = float64(0)
	goto b9
bX:
	f3 = Fn2538(m, bL, bJ)
	a = m.M
	I = f3
	goto bY
D:
	aj = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto aq
bZ:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto D
	}
ca:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto as
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto as
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cb:
	aj = base.I64_extend_i32_u(bP) | -2212217395085312
	goto aq
b0:
	c1 = 9221120237041090560
	goto b1
as:
	f4 = 0
	bN = Fn2516(m, f4, 4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[67]))
	aw = bN + f5
	c2 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(n, float64(0))
	if uint64(c2) < 4294967296 {
		goto cc
	}
	bO = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bO
	bP = bN
	goto cb
cc:
	bO = 1
	goto cd
b2:
	c3 = -2243003720663040
	goto b3
bU:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lP
	goto b
aZ:
	if bR == 6 {
		goto ce
	}
	e1 = float64(0)
cf:
	bj = e1
	goto a4
a1:
	gp = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	B = *(*int64)(unsafe.Add(a, uint32(bS+gp)))
	if B == 0 {
		dd = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = dd
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = dd
		goto l
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = B
		goto l
	}
	if B&4398046511104 != 0 {
		Fn2517(m, g+32, B)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto l
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 4665148671816368128
	goto U
a2:
	lW = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = lX
	Fn1316(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 195
	ui = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ui))
	goto U
ce:
	e1 = float64(1)
	goto cf
a5:
	mB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mC
	Fn2647(m, b+7152, b+880, 68264, 1133576)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = j
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(bV)
	dh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dh
	bW = l + bV
	uk = *(*float64)(unsafe.Add(a, uint32(bW)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = uk
	di = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = di
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mD
	J = b + 864
	D = b + 848
	gA = m.G0
	p = gA - 32
	m.G0 = p
	dj = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if dj != 1 {
		goto cg
	}
	mE = *(*int64)(unsafe.Add(a, uint32(D)+8))
	ul = *(*float64)(unsafe.Add(a, uint32(J)))
	um = *(*float64)(unsafe.Add(a, uint32(D)))
	Y = base.B2i32(mE == 1) & base.F64_eq(ul, um)
E:
	m.G0 = p + 32
	if Y == 0 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	mJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mM
	gC = *(*int32)(unsafe.Add(a, uint32(i)))
	mN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mQ
	Fn400(m, b+7152, gC, b+832, b+816)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mS
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[183]))
	gG = Fn2516(m, gE, 6)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, _consts[67]))
	bZ = gG + gH
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gF + 366
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = m2
	Fn407(m, b+7152, b+800, l2, b+784, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = m4
	gJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gJ == 0 {
		goto ci
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = m8
	aE = b + 688
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF < 6 {
		goto at
	}
	if aF&2147483519 == 67 {
		goto at
	}
	up = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.B2i32(aF != 7)|base.B2i32(base.I32_trunc_sat_f64_u(up) != 0) != 0 {
		aG = aE
		goto cj
	}
at:
	aG = b + 672
cj:
	m9 = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = na
	goto b
a6:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mA
	goto b
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j
	gK = *(*int32)(unsafe.Add(a, uint32(i)))
	nd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ng
	Fn323(m, b+7152, gK, b+656, b+640)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto s
cg:
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bY = base.I32_wrap_i64(dj)
	if bY&-129 != 67 {
		goto ck
	}
	if bX&-129 == 67 {
		mF = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = mF
		mG = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = mG
		mH = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(p))) = mH
		mI = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = mI
		gB = Fn2629(m, p+16, p)
		a = m.M
		Y = gB
		goto E
	}
ck:
	if bY != bX {
		Y = 0
		goto E
	}
	un = *(*float64)(unsafe.Add(a, uint32(J)))
	uo = *(*float64)(unsafe.Add(a, uint32(D)))
	Y = base.B2i32(base.I32_trunc_sat_f64_u(un) == base.I32_trunc_sat_f64_u(uo))
	goto E
ci:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nc
	goto b
cl:
	Fn2536(m, 42, 67584)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn2536(m, 42, 67584)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn2536(m, 42, 67584)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	nr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ns
	goto by
ai:
	nn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nq
	Fn401(m, b+5040, l2, b+448, b+432)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto bD
bx:
	switch x + -1 {
	case 0, 3:
		goto aj
	default:
		goto ai
	}
C:
	nW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nZ
	Fn401(m, b+7152, l2, b+160, b+144)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(l2)
	n0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n3
	Fn2647(m, b+7152, b+128, 88024, 1133864)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dw
	g4 = *(*int32)(unsafe.Add(a, _consts[67]))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+l2)))
	n4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	n5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	n6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n7
	Fn398(m, b+7152, g5, b+112, b+96, b+80)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = n9
	g7 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if g7 == 0 {
		goto cl
	}
	oa = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = od
	Fn1564(m, b+7152, b+64, 4488, b+48, 1133936, 1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = of
	goto bC
bE:
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = on
	goto b
bv:
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oL
	goto b
g:
	p8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = qb
	Fn534(m, b+7152, l2, b+2000, b+1984)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = qd
	Fn2647(m, b+7152, b+1968, 87832, 1124000)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dS
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(l6))) = dS
	goto bl
cm:
	Fn2536(m, 42, 67584)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = j
	pG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pJ
	Fn2647(m, b+7152, b+1952, 88024, 1124576)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dP
	hN = *(*int32)(unsafe.Add(a, uint32(i)))
	pK = *(*int64)(unsafe.Add(a, uint32(l7)))
	pL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dO
	pM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pN
	Fn811(m, b+7152, hN, b+1936, b+1920, b+1904)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = pP
	hP = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if hP == 0 {
		goto cm
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pT
	Fn1564(m, b+7152, b+1888, 4488, b+1872, 1124648, 1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = pV
	goto bs
bn:
	b2 = base.I32_wrap_i64(dz)
	b3 = base.I32_wrap_i64(a6)
	if b3&-129 != 67 {
		goto cn
	}
	if b2&-129 == 67 {
		goto co
	}
cn:
	if b3 != b2 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(e3) == base.I32_trunc_sat_f64_u(e2) {
		goto ac
	}
	goto g
co:
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = oU
	ho = Fn2629(m, b+2384, b+2368)
	a = m.M
	if ho == 0 {
		goto g
	}
	goto ac
c:
	pC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = pF
	Fn401(m, b+7152, l2, b+2032, b+2016)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto ab
bo:
	b4 = base.I32_wrap_i64(a7)
	b5 = base.I32_wrap_i64(dF)
	if b5&-129 != 67 {
		goto cp
	}
	if b4&-129 == 67 {
		goto cq
	}
cp:
	if b5 != b4 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(e4) == base.I32_trunc_sat_f64_u(e5) {
		goto ad
	}
	goto c
cq:
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = o6
	ht = Fn2629(m, b+2288, b+2272)
	a = m.M
	if ht == 0 {
		goto c
	}
	goto ad
bp:
	b6 = base.I32_wrap_i64(a8)
	b7 = base.I32_wrap_i64(dK)
	if b7&-129 != 67 {
		goto cr
	}
	if b6&-129 == 67 {
		goto cs
	}
cr:
	if b7 != b6 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(e6) != base.I32_trunc_sat_f64_u(e7) {
		goto c
	}
	goto ae
cs:
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = pf
	hx = Fn2629(m, b+2208, b+2192)
	a = m.M
	if hx == 0 {
		goto c
	}
	goto ae
B:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[91]))))
	aO = b8 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[92])))
	hC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	if uint32(hC) <= uint32(Z) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[92]))) = Z + b9
	hD = *(*int32)(unsafe.Add(a, _consts[94]))
	hE = 72
	*(*uint8)(unsafe.Add(a, uint32(hD+int32(uint32(Z)>>4)))) = uint8(hE)
	K = Z
cu:
	hG = 0
	ca = *(*int32)(unsafe.Add(a, _consts[67]))
	aa = ca + K
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = hG
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 4
	cb = K + 16
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	base.MemoryFill(m, ca+cb, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(l+K))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(K)
	goto af
bq:
	if ak == 0 {
		goto B
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = pr
	hB = Fn2522(m, b+2112)
	a = m.M
	if hB != 0 {
		goto af
	}
	goto B
ct:
	hF = Fn2538(m, b9, 72)
	a = m.M
	K = hF
	goto cu
br:
	Fn2536(m, 42, 67584)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p7
	goto b
e:
	tX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = t0
	Fn534(m, b+7152, l2, b+3072, b+3056)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = t2
	Fn2647(m, b+7152, b+3040, 87832, 1119320)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eC
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(l6))) = eC
	goto bc
cv:
	Fn2536(m, 42, 67584)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Fn2536(m, 42, 67584)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	s9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ta
	Fn2647(m, b+7152, b+2752, 68472, 1122632)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ev
	tb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = tc
	Fn2647(m, b+7152, b+2736, 68320, 1122704)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ex
	td = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = td
	te = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = te
	Fn2647(m, b+4832, b+2720, 67568, 1122776)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	tf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = tg
	Fn2647(m, b+4816, b+2704, 88024, 1122848)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ez
	eA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = eA
	jj = *(*int32)(unsafe.Add(a, uint32(i)))
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = to
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eA
	tp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = tq
	Fn810(m, b+7152, jj, b+2688, b+2672, b+2656, b+2640, b+2624, b+2608)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = tu
	Fn2647(m, b+7152, b+2592, 67568, 1118384)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = tw
	Fn2647(m, b+7136, b+2576, 68464, 1118456)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	tx = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = ty
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if jn != 0 {
		goto au
	}
	uR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	if base.I32_trunc_sat_f64_u(uR) != 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = 0
au:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if jo == 0 {
		goto cw
	}
	tz = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = tC
	Fn1564(m, b+7120, b+2560, 68464, b+2544, 1118528, 1)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if jq == 0 {
		goto cv
	}
	tD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = tG
	Fn1564(m, b+7152, b+2528, 4488, b+2512, 1122920, 1)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	tH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = tI
	P = b + 4960
	goto A
cx:
	Fn2536(m, 42, 67584)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn2536(m, 42, 67584)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn2536(m, 42, 67584)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn2536(m, 42, 67584)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn2536(m, 42, 67584)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	su = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = sv
	Fn2647(m, b+7152, b+3024, 68472, 1119392)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bb
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = sw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_convert_i32_u(ct)
	eq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = eq
	cu = l + ct
	bm = *(*float64)(unsafe.Add(a, uint32(cu)+136))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.I64_extend_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = bm
	ff = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if bb != 1 {
		goto cC
	}
	if af != 1 {
		goto h
	}
	if base.F64_ne(ff, bm) != 0 {
		goto h
	}
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
	sB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = sC
	Fn2647(m, b+7152, b+2976, 67568, 1119536)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = er
	Fn2647(m, b+7152, b+2960, 69512, 1119608)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = et
	sD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = sE
	Fn2647(m, b+4848, b+2944, 88024, 1119680)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = sI
	Fn2647(m, b+4816, b+2928, 68320, 1119752)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(i)))
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	sO = *(*int64)(unsafe.Add(a, uint32(l8)))
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = sN
	Fn397(m, b+7152, i1, b+2912, b+2896, b+2880, b+2864)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = sU
	Fn2647(m, b+7152, b+2848, 67568, 1118384)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = sW
	Fn2647(m, b+7136, b+2832, 68464, 1118456)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = sY
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if i5 != 0 {
		goto aw
	}
	uQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	if base.I32_trunc_sat_f64_u(uQ) != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = 0
aw:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if i6 == 0 {
		goto cy
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = s2
	Fn1564(m, b+7120, b+2816, 68464, b+2800, 1118528, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if i8 == 0 {
		goto cx
	}
	s3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = s6
	Fn1564(m, b+7152, b+2784, 4488, b+2768, 1119824, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = s8
	P = b + 4960
	goto A
be:
	cc = base.I32_wrap_i64(dT)
	cd = base.I32_wrap_i64(a9)
	if cd&-129 != 67 {
		goto cD
	}
	if cc&-129 == 67 {
		goto cE
	}
cD:
	if cd != cc {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fb) == base.I32_trunc_sat_f64_u(fa) {
		goto X
	}
	goto e
cE:
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = qo
	hZ = Fn2629(m, b+3952, b+3936)
	a = m.M
	if hZ == 0 {
		goto e
	}
	goto X
d:
	sq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = st
	Fn401(m, b+7152, l2, b+3104, b+3088)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto W
f:
	ra = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = rb
	Fn2647(m, b+7152, b+3584, 87896, 1118672)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ba
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = rc
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	fd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if ba != 1 {
		goto cF
	}
	if d5 != 1 {
		goto i
	}
	if base.F64_ne(fe, fd) != 0 {
		goto i
	}
F:
	rQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = rT
	Fn2647(m, b+7152, b+3360, 87832, 1119104)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ej
	rU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ei
	Fn401(m, b+7152, l2, b+3344, b+3328)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	rW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = rZ
	Fn2647(m, b+7152, b+3312, 67568, 1119176)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = el
	r0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = r1
	iI = *(*int32)(unsafe.Add(a, uint32(i)))
	r2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	r3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = r2
	Fn108(m, b+7104, iI, b+3296, b+3280)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	if iK == 0 {
		goto cB
	}
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = em
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = en
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = en
	Fn1564(m, b+7152, b+3264, 30944, b+3248, 1118096, 1)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = eo
	ep = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ep
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = r7
	Fn1564(m, b+7152, b+3232, 87832, b+3216, 1118168, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = sb
	Fn2647(m, b+7152, b+3200, 67568, 1118384)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = sd
	Fn2647(m, b+7136, b+3184, 68464, 1118456)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = sf
	iP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	if iP != 0 {
		goto ax
	}
	uP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	if base.I32_trunc_sat_f64_u(uP) != 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = 0
ax:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if iQ == 0 {
		goto cA
	}
	sg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = sj
	Fn1564(m, b+7120, b+3168, 68464, b+3152, 1118528, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if iS == 0 {
		goto cz
	}
	sk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = sn
	Fn1564(m, b+7152, b+3136, 4488, b+3120, 1119248, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = sp
	P = l5
	goto A
bf:
	cg = base.I32_wrap_i64(al)
	if cg&-129 != 67 {
		goto cG
	}
	if ab&127 == 67 {
		goto cH
	}
cG:
	if cg != ab {
		goto f
	}
	if base.I32_trunc_sat_f64_u(fc) == base.I32_trunc_sat_f64_u(bk) {
		goto Y
	}
	goto f
cH:
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qu
	h1 = Fn2629(m, b+3904, b+3888)
	a = m.M
	if h1 == 0 {
		goto f
	}
	goto Y
bi:
	Fn2536(m, 42, 67584)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2536(m, 42, 67584)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn2536(m, 42, 67584)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if aS != 33 {
		goto cI
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ri
	ip = 0
	iq = m.G0
	h = iq - 48
	m.G0 = h
	cj = *(*int32)(unsafe.Add(a, _consts[67]))
	uA = *(*float64)(unsafe.Add(a, uint32(b+3536)))
	aT = cj + base.I32_trunc_sat_f64_u(uA)
	ir = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ir == ip {
		goto cJ
	}
	is = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if is != 0 {
		goto cK
	}
cJ:
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = d6
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = d6
n:
	d8 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d8
	rj = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = rj
	ck = base.I32_wrap_i64(d8)
	if ck == 33 {
		goto cL
	}
	if ck != 6 {
		goto cM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4665131079630323712
ay:
	m.G0 = h + 48
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = rn
	iu = Fn2628(m, b+3520, 7664, 6)
	a = m.M
	bl = base.F64_convert_i32_s(iu)
cN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bl
	if base.F64_eq(bl, float64(0)) != 0 {
		goto d
	}
	d9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d9
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d9
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = rp
	L = b + 3504
	E = b + 3488
	iv = m.G0
	q = iv - 32
	m.G0 = q
	eb = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if eb != 1 {
		goto cO
	}
	rq = *(*int64)(unsafe.Add(a, uint32(E)+8))
	uC = *(*float64)(unsafe.Add(a, uint32(L)))
	uD = *(*float64)(unsafe.Add(a, uint32(E)))
	ac = base.B2i32(rq == 1) & base.F64_eq(uC, uD)
G:
	m.G0 = q + 32
	if ac != 0 {
		goto d
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = rw
	Fn2647(m, b+7152, b+3472, 68264, 1118744)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(cn)
	ee = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ee
	co = l + cn
	uG = *(*float64)(unsafe.Add(a, uint32(co)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = uG
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(co)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ef
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = rx
	N = b + 3456
	F = b + 3440
	iy = m.G0
	r = iy - 32
	m.G0 = r
	eg = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if eg != 1 {
		goto cP
	}
	ry = *(*int64)(unsafe.Add(a, uint32(F)+8))
	uH = *(*float64)(unsafe.Add(a, uint32(N)))
	uI = *(*float64)(unsafe.Add(a, uint32(F)))
	ad = base.B2i32(ry == 1) & base.F64_eq(uH, uI)
H:
	m.G0 = r + 32
	if ad == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j
	iA = *(*int32)(unsafe.Add(a, uint32(i)))
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = rE
	Fn113(m, b+4880, iA, b+3424)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = rG
	Fn2647(m, b+4864, b+3408, 68472, 1119032)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = rK
	O = b + 3392
	G = b + 3376
	iD = m.G0
	s = iD - 32
	m.G0 = s
	eh = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if eh != 1 {
		goto cQ
	}
	rL = *(*int64)(unsafe.Add(a, uint32(G)+8))
	uL = *(*float64)(unsafe.Add(a, uint32(O)))
	uM = *(*float64)(unsafe.Add(a, uint32(G)))
	ae = base.B2i32(rL == 1) & base.F64_eq(uL, uM)
I:
	m.G0 = s + 32
	if ae == 0 {
		goto d
	}
	goto F
cF:
	ch = base.I32_wrap_i64(d5)
	ci = base.I32_wrap_i64(ba)
	if ci&-129 != 67 {
		goto cR
	}
	if ch&-129 == 67 {
		goto cS
	}
cR:
	if ci != ch {
		goto i
	}
	if base.I32_trunc_sat_f64_u(fe) != base.I32_trunc_sat_f64_u(fd) {
		goto i
	}
	goto F
cS:
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = rg
	io = Fn2629(m, b+3568, b+3552)
	a = m.M
	if io != 0 {
		goto F
	}
	goto i
cI:
	bl = base.F64_convert_i32_u(base.B2i32(2 < uint32(aS&-5)) & base.B2i32(aS&-129 != 67))
	goto cN
cK:
	it = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	C = *(*int64)(unsafe.Add(a, uint32(cj+it)))
	if C == 0 {
		d7 = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = d7
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = d7
		goto n
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = C
		goto n
	}
	if C&4398046511104 != 0 {
		Fn2517(m, h+32, C)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto n
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4665148671816368128
	goto ay
cL:
	rk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = rl
	Fn1316(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 195
	uB = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(uB))
	goto ay
cO:
	cl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cm = base.I32_wrap_i64(eb)
	if cm&-129 != 67 {
		goto cT
	}
	if cl&-129 == 67 {
		rr = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = rr
		rs = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = rs
		rt = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(q))) = rt
		ru = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = ru
		iw = Fn2629(m, q+16, q)
		a = m.M
		ac = iw
		goto G
	}
cT:
	if cm != cl {
		ac = 0
		goto G
	}
	uE = *(*float64)(unsafe.Add(a, uint32(L)))
	uF = *(*float64)(unsafe.Add(a, uint32(E)))
	ac = base.B2i32(base.I32_trunc_sat_f64_u(uE) == base.I32_trunc_sat_f64_u(uF))
	goto G
cP:
	cp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cq = base.I32_wrap_i64(eg)
	if cq&-129 != 67 {
		goto cU
	}
	if cp&-129 == 67 {
		rz = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = rz
		rA = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = rA
		rB = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(r))) = rB
		rC = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = rC
		iz = Fn2629(m, r+16, r)
		a = m.M
		ad = iz
		goto H
	}
cU:
	if cq != cp {
		ad = 0
		goto H
	}
	uJ = *(*float64)(unsafe.Add(a, uint32(N)))
	uK = *(*float64)(unsafe.Add(a, uint32(F)))
	ad = base.B2i32(base.I32_trunc_sat_f64_u(uJ) == base.I32_trunc_sat_f64_u(uK))
	goto H
cQ:
	cr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cs = base.I32_wrap_i64(eh)
	if cs&-129 != 67 {
		goto cV
	}
	if cr&-129 == 67 {
		rM = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = rM
		rN = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = rN
		rO = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(s))) = rO
		rP = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = rP
		iE = Fn2629(m, s+16, s)
		a = m.M
		ae = iE
		goto I
	}
cV:
	if cs != cr {
		ae = 0
		goto I
	}
	uN = *(*float64)(unsafe.Add(a, uint32(O)))
	uO = *(*float64)(unsafe.Add(a, uint32(G)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(uN) == base.I32_trunc_sat_f64_u(uO))
	goto I
cC:
	cv = base.I32_wrap_i64(bb)
	if cv&-129 != 67 {
		goto cW
	}
	if af&127 == 67 {
		goto cX
	}
cW:
	if cv != af {
		goto h
	}
	if base.I32_trunc_sat_f64_u(ff) == base.I32_trunc_sat_f64_u(bm) {
		goto av
	}
	goto h
cX:
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = sA
	iW = Fn2629(m, b+3008, b+2992)
	a = m.M
	if iW == 0 {
		goto h
	}
	goto av
bj:
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tW
	goto b
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, eH, b, A, bD, d, c, e, n, o, af, eI, eJ, eK, bE, bF int32
	var eL, eM, bG, aQ, aR, ak, bH, eN, eO, bI, eP, bJ, eQ, bK, bL, bM int32
	var s, u, aS, eR, y, eS, bN, bO, eT, bP, eU, bQ, bR, eV, bS, B int32
	var bT, eW, bU, bV, aT, aw, eX, eY, eZ, e0, ax, e1, e2, ay, bW, bX int32
	var bY, az, e3, e4, bZ, e5, e6, J, e7, al, aU, b0, aV, e8, e9, fa int32
	var aW, aX, aY, fb, fc, b1, b2, fd, fe, ff, fg, fh, fi, fj, b3, b4 int32
	var fk, fl, b5, aZ, a0, am, b6, fm, fn, b7, fo, b8, fp, b9, ca, ag int32
	var K, ah, L, N, cb, cc, cd, a1, aA, fq, fr, fs, ft, an, fu, ce int32
	var aB, cf, fv, fw, fx, cg, ch, a2, aC, fy, fz, fA, fB, ao, fC, ci int32
	var aD, cj, fD, fE, ck, cl, fF, fG, cm, a3, a4, ap, cn, fH, fI, co int32
	var fJ, cp, fK, cq, cr, C, O, P, Q, R, cs, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, ct, cu, a5, aE, fV, fW, fX, fY, ai, cv, fZ int32
	var aF, f0, f1, f2, a6, a7, a8, f3, f4, a9, f5, f6, cw, ba, bb, aq int32
	var cx, f7, f8, cy, f9, cz, ga, cA, cB, k, i, l, g, j, bc, gb int32
	var gc, gd, cC, cD, ge, cE, cF, gf, cG, cH, bd, aG, gg, gh, gi, gj int32
	var aH, gk, gl, aI, cI, cJ, cK, ar, gm, gn, cL, gp, gq, S, gr, as int32
	var be, cM, bf, gs, gt, gu, bg, bh, bi, gv, gw, cN, cO, gx, gy, at int32
	var bj, gz, w, cP, gA, cQ, bk, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, cR, gL, cS, cT, bl, aJ, gM, gN, gO, gP, aK, gQ, gR, aL, cU int32
	var cV, cW, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, cX int32
	var cY, g5, g6, cZ, bm, bn, au, c0, g7, g8, c1, g9, c2, ha, c3, c4 int32
	var r, v, c5, hb, hc, hd, he, hf, hg, hh, c6, aj, hi, hj, q, c7 int32
	var bo, hk, hl, hm, c8, hn, ho, hp, c9, hq, da, hr, db, hs, ht, hu int32
	var hv, V, W, X, Y, Z, hw, hx, D, E, F, G, H, hy, hz, T int32
	var hA, av, bp, dc, bq, hB, hC, hD, br, bs, bt, hE, hF, dd, de, hG int32
	var bu, bv, bw, hH, df, dg, bx, dh, di, hI, by, hJ, hK, hL, hM, hN int32
	var hO int32
	var p, x, bz, dj, hP, dk, hQ, aa, hR, U, dl, dm, dn, do, dp, dq float64
	var hS, hT, h, hU, hV, dr, hW, hX, hY, hZ, h0, ds, dt, du, dv, h1 float64
	var h2, h3, t, h4, dw, dx, h5, h6, dy, dz, dA, dB, h7, ab, I, h8 float64
	var h9 float64
	var f, ia, ib, dC, dD, dE, ic, dF, dG, id, dH, ie, ig, ih, dI, dJ int64
	var ii, ij, ik, il, dK, dL, dM, dN, aM, im, in, io, ip, dO, dP, iq int64
	var dQ, ir, is, it, iu, iv, iw, ix, dR, iy, iz, dS, dT, iA, iB, dU int64
	var dV, iC, iD, dW, dX, iE, bA, iF, iG, dY, iH, iI, iJ, iK, iL, iM int64
	var iN, dZ, d0, iO, iP, d1, d2, iQ, iR, iS, iT, iU, iV, iW, iX, aN int64
	var iY, iZ, i0, i1, d3, d4, i2, d5, d6, i3, i4, i5, i6, d7, i7, d8 int64
	var d9, ea, eb, i8, ec, i9, ja, jb, ed, ee, jc, jd, je, jf, ef, eg int64
	var jg, eh, ac, ei, ej, ek, el, jh, ji, jj, jk, jl, jm, jn, jo, jp int64
	var jq, jr, js, em, en, jt, ju, bB, jv, jw, jx, eo, jy, ep, eq, jz int64
	var jA, jB, jC, jD, jE, er, jF, es, et, jG, jH, jI, jJ, jK, jL, z int64
	var jM, jN, eu, ev, ew, aO, jO, aP, ex, jP, jQ, jR, jS, jT, jU, ey int64
	var ad, ez, eA, jV, jW, jX, jY, jZ, eB, j0, bC, j1, j2, j3, eC, j4 int64
	var j5, j6, j7, eD, eE, j8, j9, ka, kb, kc, kd, eF, eG, ke, kf, kg int64
	var kh, ki, kj, kk, kl, km, kn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eK, eM, eN, fj, fl, fm, fE, fG, fH, fO, f4, f6, f7, gJ, gV, g4
	_, _, _, _ = g6, g7, hd, hw
	ae = 0
	eH = m.G0
	b = eH - 4320
	m.G0 = b
	A = b + 2184
	bD = -1
	d = ae
	c = ae
	e = ae
	n = ae
	o = ae
	p = float64(0)
	af = ae
K:
	switch bD + -1 {
	case 0:
		bM = af
		goto n
	case 1:
		ag = d
		K = c
		ah = e
		L = n
		N = o
		aa = p
		cb = af
		goto o
	case 2:
		C = d
		O = c
		P = e
		Q = n
		R = o
		U = p
		cs = af
		goto p
	case 3:
		k = d
		i = c
		l = e
		g = n
		j = o
		h = p
		bc = af
		goto q
	case 4:
		r = n
		v = o
		t = p
		c5 = af
		goto r
	default:
	}
	if 33030144 <= uint32(b+2208) {
		goto s
	}
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eI-(b+2208)) < 131073 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	Fn936(m, b+2208)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
s:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f
	eK = 0
	bE = *(*int32)(unsafe.Add(a, _consts[182]))
	bF = bE + 1
	*(*int32)(unsafe.Add(a, _consts[182])) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f
	eL = *(*int32)(unsafe.Add(a, _consts[188]))
	if bE < eL {
		bJ = bF
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	eM = 0
	bG = *(*int32)(unsafe.Add(a, _consts[182]))
	aQ = *(*int32)(unsafe.Add(a, _consts[188]))
	if bG <= aQ {
		bH = aQ
		goto L
	}
	aR = aQ
M:
	if aR != 0 {
		goto N
	}
	ak = 8
O:
	if ak < bG {
		aR = ak
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = ak
	bH = ak
L:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[189]))
	bI = Fn932(m, eO, bH*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[189])) = bI
	if bI != 0 {
		goto P
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 4320
	return
Q:
	km = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kn
	goto e
a:
	hH = int32(m.ExcTag)
	kl = int64(m.ExcVals[0])
	m.ExcPending = 0
	if hH == 0 {
		goto R
	}
	m.ExcPending = 1
S:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = I
	hy = 0
	hz = m.G0
	T = hz - 32
	m.G0 = T
	hA = *(*int32)(unsafe.Add(a, _consts[67]))
	av = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[207])))
	bp = Fn2607(m, av, av)
	a = m.M
	dc = av << 3
	if dc == hy {
		goto T
	}
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
	hB = *(*int32)(unsafe.Add(a, uint32(bq+bp)+4))
	base.MemoryCopy(m, bq+hB, bq+91152, dc)
T:
	if av < 1 {
		goto U
	}
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[67]))
	br = 91152
	bs = hC
	bt = hD
V:
	eF = *(*int64)(unsafe.Add(a, uint32(bt+br)))
	if eF&-8796093022208 != -1618481116086272 {
		dd = bt
		goto W
	}
	hE = Fn2616(m, base.I32_wrap_i64(eF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(T)+16)) = base.F64_convert_i32_u(hE)
	eG = 72
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = eG
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = eG
	ke = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(T))) = ke
	Fn2613(m, bp, bs, T)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, _consts[67]))
	dd = hF
W:
	de = bs + 1
	if av != de {
		br = br + 8
		bs = de
		bt = dd
		goto V
	}
U:
	m.G0 = T + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(bp)
	hG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hG == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = I
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ki
	bu = b + 96
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bv < 6 {
		goto u
	}
	if bv&2147483519 == 67 {
		goto u
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.B2i32(bv != 7)|base.B2i32(base.I32_trunc_sat_f64_u(h8) != 0) != 0 {
		bw = bu
		goto X
	}
u:
	bw = b + 80
X:
	kj = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kk
	goto e
c:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = hx + -1
	D = V
	E = W
	F = X
	G = Y
	H = Z
	I = ab
	goto b
r:
	if c5 != 0 {
		goto Y
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn1017(m, b+1416, b+64, b+48, b+32, b+16)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b))) = jN
	Fn2534(m, b)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto d
i:
	g4 = 0
	cX = *(*int32)(unsafe.Add(a, _consts[182]))
	cY = cX + 1
	*(*int32)(unsafe.Add(a, _consts[182])) = cY
	g5 = *(*int32)(unsafe.Add(a, _consts[188]))
	if cX < g5 {
		c2 = cY
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	g6 = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[182]))
	bm = *(*int32)(unsafe.Add(a, _consts[188]))
	if cZ <= bm {
		c0 = bm
		goto Z
	}
	bn = bm
aa:
	if bn != 0 {
		goto ab
	}
	au = 8
ac:
	if au < cZ {
		bn = au
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = au
	c0 = au
Z:
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[189]))
	c1 = Fn932(m, g8, c0*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[189])) = c1
	if c1 != 0 {
		goto ad
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if bc != 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d4
	hU = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d4
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i2
	Fn2647(m, b+2064, b+720, 328, 1146392)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	d5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d5
	d6 = 4679379650814672896
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d5
	Fn1174(m, b+1664, b+704, b+688)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = i6
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	hV = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hV
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d7
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i7
	Fn2647(m, b+1632, b+672, 328, 1146464)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	cC = 0
	cD = Fn2516(m, cC, 6)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, _consts[67]))
	cE = cD + ge
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE))) = l + 160
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	dr = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = dr
	cF = b + 1968
	gf = 2
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[208])))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[91]))))
	bd = cG * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[92])))
	gg = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[93])))
	if uint32(gg) <= uint32(aG) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[92]))) = aG + cH
	gh = *(*int32)(unsafe.Add(a, _consts[94]))
	gi = 7
	*(*uint8)(unsafe.Add(a, uint32(gh+int32(uint32(aG)>>4)))) = uint8(gi)
	aH = aG
ag:
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cF))) = base.F64_convert_i32_u(aH)
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[67]))
	aI = gl + aH
	*(*uint16)(unsafe.Add(a, uint32(aI)+2)) = uint16(gf)
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(gk)
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = 65536
	cI = aH + 16
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto ah
	}
	cK = cJ
ai:
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cK
	hW = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ar = j + base.I32_trunc_sat_f64_u(hW)
	gm = 1538
	*(*uint16)(unsafe.Add(a, uint32(ar)+16)) = uint16(gm)
	*(*float64)(unsafe.Add(a, uint32(ar)+32)) = dr
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = 4607182418800017408
	gn = 2
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(gn)
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	if cL != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	gp = 0
	gq = m.G0
	S = gq - 32
	m.G0 = S
	gr = *(*int32)(unsafe.Add(a, _consts[67]))
	as = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[210])))
	be = Fn2607(m, as, as)
	a = m.M
	cM = as << 3
	if cM == gp {
		goto ak
	}
	bf = *(*int32)(unsafe.Add(a, _consts[67]))
	gs = *(*int32)(unsafe.Add(a, uint32(bf+be)+4))
	base.MemoryCopy(m, bf+gs, bf+91104, cM)
ak:
	if as < 1 {
		goto al
	}
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[67]))
	bg = 91104
	bh = gt
	bi = gu
am:
	ea = *(*int64)(unsafe.Add(a, uint32(bi+bg)))
	if ea&-8796093022208 != -1618481116086272 {
		cN = bi
		goto an
	}
	gv = Fn2616(m, base.I32_wrap_i64(ea))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(S)+16)) = base.F64_convert_i32_u(gv)
	eb = 72
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = eb
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = eb
	i8 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(S))) = i8
	Fn2613(m, be, bh, S)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, _consts[67]))
	cN = gw
an:
	cO = bh + 1
	if as != cO {
		bg = bg + 8
		bh = cO
		bi = cN
		goto am
	}
al:
	m.G0 = S + 32
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ec
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(be)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ec
	Fn1489(m, b+1600, b+656, 1059344, b+640)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
ao:
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ed
	ee = 4679379650814672896
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ed
	je = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jf
	Fn1173(m, b+1568, b+624, b+608, b+592)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 4607182418800017408
	ef = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ef
	hX = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = hX
	*(*int64)(unsafe.Add(a, uint32(k))) = ef
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	hY = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hY
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eg
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jg
	at = b + 1552
	bj = b + 576
	gz = m.G0
	w = gz - 48
	m.G0 = w
	cP = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if cP == 6 {
		goto ap
	}
	if cP != 33 {
		goto aq
	}
	gA = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[67]))
	hZ = *(*float64)(unsafe.Add(a, uint32(bj)))
	bk = cQ + base.I32_trunc_sat_f64_u(hZ)
	gB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gB == gA {
		goto ar
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if gC != 0 {
		goto as
	}
ar:
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = eh
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = eh
f:
	ej = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ek
	*(*int64)(unsafe.Add(a, uint32(w))) = ek
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ej
	Fn1254(m, at, w)
	a = m.M
w:
	m.G0 = w + 48
	el = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(el+-1) {
		goto at
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) != 1 {
		goto j
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	cR = b + 1536
	gL = 4
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[91]))))
	bl = cS * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[92])))
	gM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[93])))
	if uint32(gM) <= uint32(aJ) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[92]))) = aJ + cT
	gN = *(*int32)(unsafe.Add(a, _consts[94]))
	gO = 7
	*(*uint8)(unsafe.Add(a, uint32(gN+int32(uint32(aJ)>>4)))) = uint8(gO)
	aK = aJ
aw:
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cR))) = base.F64_convert_i32_u(aK)
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[67]))
	aL = gR + aK
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(gL)
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(gQ)
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = 65536
	cU = aK + 16
	cV = 2147483647
	if uint32(cU) < uint32(cV) {
		goto ax
	}
	cW = cV
ay:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cW
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jo
	Fn2647(m, b+2000, b+544, 328, 1146536)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = js
	Fn1181(m, b+1520, b+528, b+512)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = -2251799813685248
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	em = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = em
	Fn1751(m, b+1496, b+496, b+480, b+464, 0, b+1512)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = gW + -1
az:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bB
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jv
	if 1 < uint64(bB+-1) {
		goto aA
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == 1 {
		goto x
	}
g:
	if bc == 0 {
		V = k
		W = i
		X = l
		Y = g
		Z = j
		ab = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jL
	Fn2534(m, b+320)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto d
k:
	f4 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 0
	d3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d3
	hT = *(*float64)(unsafe.Add(a, uint32(b)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = hT
	*(*int64)(unsafe.Add(a, uint32(C))) = d3
	*(*int32)(unsafe.Add(a, _consts[182])) = a9
	f5 = *(*int32)(unsafe.Add(a, _consts[188]))
	if a9 <= f5 {
		cz = a9
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = U
	f6 = 0
	cw = *(*int32)(unsafe.Add(a, _consts[182]))
	ba = *(*int32)(unsafe.Add(a, _consts[188]))
	if cw <= ba {
		cx = ba
		goto aB
	}
	bb = ba
aC:
	if bb != 0 {
		goto aD
	}
	aq = 8
aE:
	if aq < cw {
		bb = aq
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = aq
	cx = aq
aB:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[189]))
	cy = Fn932(m, f8, cx*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[189])) = cy
	if cy != 0 {
		goto aF
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = U
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	Fn1726(m, b+1712, b+752, b+736)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i1
	goto k
aG:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = fP + -1
	iE = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iE
	bA = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bA
	if 1 < uint64(bA+-1) {
		goto aH
	}
	dn = *(*float64)(unsafe.Add(a, _consts[190]))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) != 1 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
aI:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(dY+-1) {
		goto aJ
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) != 1 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iK
	Fn2647(m, b+2192, b+1216, 90888, 1146824)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if iL&4294967167 != 67 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	fU = 2
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[91]))))
	a5 = ct * 12
	aE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[92])))
	fV = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[93])))
	if uint32(fV) <= uint32(aE) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[92]))) = aE + cu
	fW = *(*int32)(unsafe.Add(a, _consts[94]))
	fX = 72
	*(*uint8)(unsafe.Add(a, uint32(fW+int32(uint32(aE)>>4)))) = uint8(fX)
	ai = aE
aM:
	cv = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[67]))
	aF = fZ + ai
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aF))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iN
	Fn2647(m, b+1288, b+1200, 90888, 1146896)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d0
	Fn2613(m, ai, 0, b+1184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iP
	Fn2647(m, b+1272, b+1168, 90888, 1146968)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d2
	Fn2613(m, ai, 1, b+1152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ai)
	f2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f2 == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iT
	a6 = b + 1136
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if a7 < 6 {
		goto z
	}
	if a7&2147483519 == 67 {
		goto z
	}
	hS = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(a7 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hS) != 0) != 0 {
		a8 = a6
		goto aO
	}
z:
	a8 = b + 1120
aO:
	iU = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iV
	goto e
p:
	if cs != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = U
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ix
	Fn1540(m, b+1760, b+848)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(dR+-1) {
		goto aQ
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto A
	}
	goto l
B:
	fE = 0
	ck = *(*int32)(unsafe.Add(a, _consts[182]))
	cl = ck + 1
	*(*int32)(unsafe.Add(a, _consts[182])) = cl
	fF = *(*int32)(unsafe.Add(a, _consts[188]))
	if ck < fF {
		cp = cl
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	fG = 0
	cm = *(*int32)(unsafe.Add(a, _consts[182]))
	a3 = *(*int32)(unsafe.Add(a, _consts[188]))
	if cm <= a3 {
		cn = a3
		goto aR
	}
	a4 = a3
aS:
	if a4 != 0 {
		goto aT
	}
	ap = 8
aU:
	if ap < cm {
		a4 = ap
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = ap
	cn = ap
aR:
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[189]))
	co = Fn932(m, fI, cn*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[189])) = co
	if co != 0 {
		goto aV
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if cb != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aa
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[91]))))
	a1 = cc * 12
	aA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[92])))
	fq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[93])))
	if uint32(fq) <= uint32(aA) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[92]))) = aA + cd
	fr = *(*int32)(unsafe.Add(a, _consts[94]))
	fs = 72
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(aA)>>4)))) = uint8(fs)
	an = aA
aY:
	fu = 0
	ce = *(*int32)(unsafe.Add(a, _consts[67]))
	aB = ce + an
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 4
	cf = an + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	base.MemoryFill(m, ce+cf, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(K))) = 72
	*(*int32)(unsafe.Add(a, uint32(N+an))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(an)
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = N
	im = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aM
	Fn1322(m, b+1792, b+944, b+928, b+912)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
aZ:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(K))) = 37
	*(*int32)(unsafe.Add(a, _consts[182])) = fx + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = L
	iq = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iq
	hR = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hR
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[91]))))
	a2 = cg * 12
	aC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92])))
	fy = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[93])))
	if uint32(fy) <= uint32(aC) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92]))) = aC + ch
	fz = *(*int32)(unsafe.Add(a, _consts[94]))
	fA = 72
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(aC)>>4)))) = uint8(fA)
	ao = aC
a1:
	fC = 0
	ci = *(*int32)(unsafe.Add(a, _consts[67]))
	aD = ci + ao
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fC
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 4
	cj = ao + 16
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aD))) = fw
	base.MemoryFill(m, ci+cj, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(N+ao))) = 0
	dQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = aa
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dQ
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iv
	Fn1322(m, b+1776, b+896, b+880, b+864)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	V = ag
	W = K
	X = ah
	Y = L
	Z = N
	ab = aa
	goto c
n:
	if bM != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	x = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = x
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	u = s + l1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	bz = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.I64_extend_i32_u(aS) & 255
	if 1 < uint32((aS+-1)&255) {
		goto a2
	}
	dj = float64(0)
	if base.F64_gt(bz, dj)|base.F64_lt(bz, dj) == 1 {
		goto D
	}
	goto i
t:
	eQ = *(*int32)(unsafe.Add(a, _consts[189]))
	bK = eQ + bJ*164 + -164
	bL = b + 1268
	if bL == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	bM = 0
	goto n
P:
	eP = *(*int32)(unsafe.Add(a, _consts[182]))
	bJ = eP
	goto t
N:
	ak = aR << 1
	goto O
a3:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	y = *(*int32)(unsafe.Add(a, _consts[183]))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+2160))
	if eS == 6 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	bN = 0
	bO = Fn2516(m, bN, 6)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, _consts[67]))
	bP = bO + eT
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bP))) = y + 158
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2168)) = base.F64_convert_i32_u(bO)
a4:
	hP = *(*float64)(unsafe.Add(a, uint32(b)+2168))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = hP
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dC
	dD = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dE
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dC
	Fn1172(m, b+2144, b+1088, b+1072, 132808088)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	bQ = 0
	bR = Fn2516(m, bQ, 6)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[67]))
	bS = bR + eV
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS))) = y + 159
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	dk = base.F64_convert_i32_u(bR)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = dk
	B = b + 2136
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	bT = b + 2112
	eW = 2
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[208])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[91]))))
	aT = bU * 12
	aw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[92])))
	eX = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[93])))
	if uint32(eX) <= uint32(aw) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[92]))) = aw + bV
	eY = *(*int32)(unsafe.Add(a, _consts[94]))
	eZ = 7
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(aw)>>4)))) = uint8(eZ)
	ax = aw
a6:
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_convert_i32_u(ax)
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[67]))
	ay = e2 + ax
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(eW)
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(e1)
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 65536
	bW = ax + 16
	bX = 2147483647
	if uint32(bW) < uint32(bX) {
		goto a7
	}
	bY = bX
a8:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bY
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	az = s + base.I32_trunc_sat_f64_u(hQ)
	e3 = 6
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(e3)
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = dk
	e4 = 1
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(e4)
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	if bZ != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	e5 = 0
	e6 = m.G0
	J = e6 - 32
	m.G0 = J
	e7 = *(*int32)(unsafe.Add(a, _consts[67]))
	al = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[213])))
	aU = Fn2607(m, al, al)
	a = m.M
	b0 = al << 3
	if b0 == e5 {
		goto ba
	}
	aV = *(*int32)(unsafe.Add(a, _consts[67]))
	e8 = *(*int32)(unsafe.Add(a, uint32(aV+aU)+4))
	base.MemoryCopy(m, aV+e8, aV+91080, b0)
ba:
	if al < 1 {
		goto bb
	}
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[67]))
	aW = 91080
	aX = e9
	aY = fa
bc:
	dF = *(*int64)(unsafe.Add(a, uint32(aY+aW)))
	if dF&-8796093022208 != -1618481116086272 {
		b1 = aY
		goto bd
	}
	fb = Fn2616(m, base.I32_wrap_i64(dF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(J)+16)) = base.F64_convert_i32_u(fb)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = dG
	id = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(J))) = id
	Fn2613(m, aU, aX, J)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, _consts[67]))
	b1 = fc
bd:
	b2 = aX + 1
	if al != b2 {
		aW = aW + 8
		aX = b2
		aY = b1
		goto bc
	}
bb:
	m.G0 = J + 32
	dH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dH
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dH
	Fn1489(m, b+1872, b+1056, 1059272, b+1040)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
be:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dI
	dJ = 4679379650814672896
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dI
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = il
	Fn1173(m, b+1840, b+1024, b+1008, b+992)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	ff = Fn1368(m)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 7
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dK
	dL = 4665148671816368128
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(ff)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dL
	fh = Fn2628(m, b+976, 7664, 6)
	a = m.M
	if fh == 0 {
		goto B
	}
	dM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dM
	dN = 4678836492070551552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dN
	fi = Fn2522(m, b+960)
	a = m.M
	if fi == 0 {
		goto B
	}
	fj = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[182]))
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, _consts[182])) = b4
	fk = *(*int32)(unsafe.Add(a, _consts[188]))
	if b3 < fk {
		b8 = b4
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	fl = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[182]))
	aZ = *(*int32)(unsafe.Add(a, _consts[188]))
	if b5 <= aZ {
		b6 = aZ
		goto bf
	}
	a0 = aZ
bg:
	if a0 != 0 {
		goto bh
	}
	am = 8
bi:
	if am < b5 {
		a0 = am
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = am
	b6 = am
bf:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[189]))
	b7 = Fn932(m, fn, b6*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[189])) = b7
	if b7 != 0 {
		goto bj
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	if aS&255 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = x
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ib
	eR = Fn2522(m, b+1104)
	a = m.M
	if eR == 0 {
		goto i
	}
	goto D
a5:
	e0 = Fn2538(m, bV, 7)
	a = m.M
	ax = e0
	goto a6
a7:
	bY = bW
	goto a8
a9:
	*(*uint16)(unsafe.Add(a, uint32(az)+6)) = uint16(bZ)
	goto be
E:
	fp = *(*int32)(unsafe.Add(a, _consts[189]))
	b9 = fp + b8*164 + -164
	ca = b + 1268
	if ca == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	ag = A
	K = B
	ah = y
	L = u
	N = s
	aa = x
	cb = 0
	goto o
bj:
	fo = *(*int32)(unsafe.Add(a, _consts[182]))
	b8 = fo
	goto E
bh:
	am = a0 << 1
	goto bi
bk:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dO = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dO
	dP = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dP
	goto aZ
aX:
	ft = Fn2538(m, cd, 72)
	a = m.M
	an = ft
	goto aY
a0:
	fB = Fn2538(m, ch, 72)
	a = m.M
	ao = fB
	goto a1
C:
	fK = *(*int32)(unsafe.Add(a, _consts[189]))
	cq = fK + cp*164 + -164
	cr = b + 1268
	if cr == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	C = A
	O = B
	P = y
	Q = u
	R = s
	U = x
	cs = 0
	goto p
aV:
	fJ = *(*int32)(unsafe.Add(a, _consts[182]))
	cp = fJ
	goto C
aT:
	ap = a4 << 1
	goto aU
bl:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dW = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dX
	goto k
A:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dS
	dT = 4679345016198397952
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = U
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dS
	Fn1172(m, b+1744, b+816, b+800, 1865583036)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dV
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iD
	Fn1726(m, b+2128, b+784, b+768)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto k
aQ:
	if dR == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = U
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iz
	fL = Fn2522(m, b+832)
	a = m.M
	if fL == 0 {
		goto l
	}
	goto A
aH:
	if bA == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	iF = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iF
	fQ = 0
	iG = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iG
	fR = Fn2522(m, b+1248)
	a = m.M
	if fR == fQ {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	goto aI
aJ:
	if dY == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = p
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iI
	fS = Fn2522(m, b+1232)
	a = m.M
	if fS == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = p
		goto b
	}
	goto aK
aL:
	fY = Fn2538(m, cu, 72)
	a = m.M
	ai = fY
	goto aM
aN:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iX
	goto e
y:
	ga = *(*int32)(unsafe.Add(a, _consts[189]))
	cA = ga + cz*164 + -164
	cB = b + 1268
	if cB == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	k = C
	i = O
	l = P
	g = Q
	j = R
	h = U
	bc = 0
	goto q
aF:
	f9 = *(*int32)(unsafe.Add(a, _consts[182]))
	cz = f9
	goto y
aD:
	aq = bb << 1
	goto aE
bm:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = gK + -1
	jj = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jj
	jk = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jk
	goto az
af:
	gj = Fn2538(m, cH, 7)
	a = m.M
	aH = gj
	goto ag
ah:
	cK = cI
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(ar)+6)) = uint16(cL)
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 2
	gE = *(*int32)(unsafe.Add(a, _consts[67]))
	h0 = *(*float64)(unsafe.Add(a, uint32(bj)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(h0))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[214]))))
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(int32(uint32(gG)>>4) & 1)
	goto w
aq:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	goto w
as:
	gD = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ac = *(*int64)(unsafe.Add(a, uint32(cQ+gD)))
	if ac == 0 {
		ei = 0
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = ei
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = ei
		goto f
	}
	if !(18444492273895866367 < uint64(ac)) {
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = ac
		goto f
	}
	if ac&4398046511104 != 0 {
		Fn2517(m, w+32, ac)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	Fn2536(m, 42, 68128)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto d
at:
	if el == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ji
	gH = Fn2522(m, b+560)
	a = m.M
	if gH != 0 {
		goto au
	}
	goto j
av:
	gP = Fn2538(m, cT, 7)
	a = m.M
	aK = gP
	goto aw
ax:
	cW = cU
	goto ay
x:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if gY != 0 {
		goto bn
	}
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(h1) == 0 {
		goto bo
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eo
	h2 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eo
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jy
	Fn2647(m, b+1984, b+432, 328, 1146608)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ep = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ep
	eq = 4679379650814672896
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ep
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jC
	Fn1173(m, b+1480, b+416, b+400, b+384)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jE
	goto g
aA:
	if bB == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jx
	gX = Fn2522(m, b+448)
	a = m.M
	if gX == 0 {
		goto g
	}
	goto x
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	er = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = er
	h3 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jF
	Fn2647(m, b+1984, b+368, 328, 1146680)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	es = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = es
	et = 4679379650814672896
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = h
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = es
	Fn1262(m, b+1448, b+352, b+336)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jJ
	goto g
v:
	ha = *(*int32)(unsafe.Add(a, _consts[189]))
	c3 = ha + c2*164 + -164
	c4 = b + 1268
	if c4 == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	r = u
	v = s
	t = x
	c5 = 0
	goto r
ad:
	g9 = *(*int32)(unsafe.Add(a, _consts[182]))
	c2 = g9
	goto v
ab:
	au = bn << 1
	goto ac
bp:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = he + -1
	eu = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = t
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ew
	h4 = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ev
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ew
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn1726(m, b+1336, b+304, b+288)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aP
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ex
	if 1 < uint64(aP+-1) {
		goto bq
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto F
	}
m:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bC
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = j1
	if 1 < uint64(bC+-1) {
		goto br
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) == 1 {
		goto G
	}
	V = d
	W = c
	X = e
	Y = r
	Z = v
	ab = t
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jS
	Fn2647(m, b+2064, b+256, 91120, 1146752)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if c6 != 33 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jU
	aj = b + 1304
	hi = 0
	hj = m.G0
	q = hj - 48
	m.G0 = q
	c7 = *(*int32)(unsafe.Add(a, _consts[67]))
	h5 = *(*float64)(unsafe.Add(a, uint32(b+240)))
	bo = c7 + base.I32_trunc_sat_f64_u(h5)
	hk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hk == hi {
		goto bt
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if hl != 0 {
		goto bu
	}
bt:
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = ey
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ey
h:
	eA = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eA
	jV = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jV
	c8 = base.I32_wrap_i64(eA)
	if c8 == 33 {
		goto bv
	}
	if c8 != 6 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4665131079630323712
H:
	m.G0 = q + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jZ
	hn = Fn2628(m, b+224, 7648, 8)
	a = m.M
	dz = base.F64_convert_i32_s(hn)
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = dz
	eB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eB
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = j0
	goto m
bq:
	if aP == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jQ
	hg = Fn2522(m, b+272)
	a = m.M
	if hg == 0 {
		goto m
	}
	goto F
bs:
	if c6 == 6 {
		goto by
	}
	dy = float64(0)
bz:
	dz = dy
	goto bx
bu:
	hm = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(c7+hm)))
	if ad == 0 {
		ez = 0
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = ez
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = ez
		goto h
	}
	if !(18444492273895866367 < uint64(ad)) {
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = ad
		goto h
	}
	if ad&4398046511104 != 0 {
		Fn2517(m, q+32, ad)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto h
bw:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4665148671816368128
	goto H
bv:
	jW = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = jX
	Fn1316(m, q+32, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 195
	h6 = *(*float64)(unsafe.Add(a, uint32(q)+32))
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h6))
	goto H
by:
	dy = float64(1)
	goto bz
G:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if eC == 0 {
		goto bA
	}
	if eC != 7 {
		goto I
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(h7) != 0 {
		goto I
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	Fn2536(m, 42, 68400)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto d
br:
	if bC == 0 {
		V = d
		W = c
		X = e
		Y = r
		Z = v
		ab = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j3
	ho = Fn2522(m, b+208)
	a = m.M
	if ho == 0 {
		V = d
		W = c
		X = e
		Y = r
		Z = v
		ab = t
		goto c
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	c9 = 0
	hq = *(*int32)(unsafe.Add(a, _consts[183]))
	da = Fn2516(m, c9, 6)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, _consts[67]))
	db = da + hr
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(db))) = hq + 161
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(da)
	hs = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if hs != 32 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j7
	Fn1319(m, b+1984, b+128, b+112)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	V = d
	W = c
	X = e
	Y = r
	Z = v
	ab = t
	goto c
bB:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eE
	Fn2647(m, b+1920, b+192, 91120, 1469024)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = t
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kd
	Fn1715(m, b+1984, b+176, b+160, b+144)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	V = d
	W = c
	X = e
	Y = r
	Z = v
	ab = t
	goto c
R:
	df = int32(kl)
	m.G0 = b
	dg = *(*int32)(unsafe.Add(a, uint32(df+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = b + 1268
	di = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if di == 0 {
		goto J
	}
	if dh == 0 {
		goto J
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if hI == dh {
		goto bC
	}
	by = 0
bD:
	if by != 0 {
		h9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
		hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
		hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
		hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
		hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
		hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
		bD = by
		d = hM
		c = hN
		e = hL
		n = hK
		o = hJ
		p = h9
		af = dg
		goto K
	}
	Fn21(m, bx, dg)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	by = di
	goto bD
}
