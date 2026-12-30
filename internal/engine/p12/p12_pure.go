package p12

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p11"
	"unsafe"
)

func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var ja, b, jb, jc, r, ac, c, jd, je, jf, aA, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, bd, jr, js, jt, ju, be, jv, jw, jx, bf int32
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, bg, jH, jI, jJ, jK, jL, jM int32
	var jN, bh, jO, jP, jQ, jR, jS, jT, jU, bi, jV, jW, jX, jY, jZ, bj int32
	var j0, j1, j2, j3, j4, bk, j5, j6, j7, j8, bl, j9, ka, kb, kc, bm int32
	var kd, ke, kf, bn, kg, kh, ki, bo, bp, kj, kk, kl, km, kn, ko, bq int32
	var kp, kq, kr, ks, kt, br, ku, kv, kw, kx, bs, ky, kz, kA, bt, kB int32
	var kC, kD, bu, kE, kF, kG, bv, kH, kI, kJ, bw, kK, bx, by, kL, kM int32
	var kN, bz, aB, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, k2, aC, k3, k4, k5, k6, k7, bA, k8, k9, e, bB, aD, la, lb int32
	var lc, bC, ld, le, lf, lg, lh, li, lj, lk, bD, ll, lm, f, bE, aE int32
	var ln, lo, lp, bF, lq, lr, ls, bG, lt, lu, g, bH, aF, lv, lw, lx int32
	var bI, ly, lz, bJ, lA, lB, lC, lD, lE, bK, lF, lG, lH, lI, lJ, lK int32
	var bL, lL, lM, lN, lO, lP, lQ, bM, lR, lS, lT, lU, lV, lW, lX, lY int32
	var bN, lZ, ma, mb, mc, md, me, mf, mg, mh, mi, mj, bO, bP, mk, ml int32
	var mm, mn, bQ, mo, mp, mq, bR, mr, ms, aG, mt, mu, h, bS, aH, mv int32
	var mw, mx, bT, bU, bV, my, mz, mA, mB, mC, D, bW, bX, mD, X, mE int32
	var mF, mG, mH, bY, mI, mJ, i, bZ, aI, mK, mL, mM, b0, mN, b1, mO int32
	var mP, mQ, mR, mS, mT, b2, mU, mV, j, b3, aJ, mW, mX, mY, b4, mZ int32
	var b5, m0, m1, m2, m3, m4, b6, m5, m6, k, b7, aK, m7, m8, m9, b8 int32
	var na, nb, nc, nd, ne, nf, ng, nh, b9, ni, nj, l, ca, aL, nk, nl int32
	var nm, cb, nn, aM, no, np, nq, nr, ns, nt, Y, V, nu, E, cc, cd int32
	var nv, ad, nw, nx, Z, W, ny, F, ce, cf, nz, ae, cg, nA, nB, n int32
	var ch, aN, nC, nD, nE, ci, nF, aO, nG, nH, nI, nJ, nK, cj, nL, nM int32
	var o, ck, aP, nN, nO, nP, cl, nQ, aQ, nR, nS, nT, nU, nV, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, cm, cn, co, aR, af int32
	var n9, oa, ob, aa, ag, oc, cp, od, aS, cq, cr, oe, of, cs, og, oh int32
	var oi, oj, ok, ol, om, on, ct, cu, cv, aT, ah, oo, op, oq, ab, ai int32
	var or, cw, os, aU, cx, cy, ot, ou, cz, ov, ow, ox, oy, oz, cA, oA int32
	var oB, p, cB, aV, oC, oD, oE, cC, oF, oG, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, oP, oQ, oR, oS, oT, oU, oV, cD, oW, oX, q, cE, aW, oY int32
	var oZ, o0, cF, o1, aX, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc int32
	var pd, pe, pf, pg, ph, pi, cG, pj, pk, pl, pm, pn, po, pp, cH, pq int32
	var pr int32
	var d, cI, cJ, ps, pt, cK, cL, pu, pv, cM, cN, pw, px, cO, cP, py int64
	var pz, cQ, cR, pA, pB, cS, cT, pC, pD, cU, cV, pE, pF, cW, cX, pG int64
	var pH, aj, cY, cZ, pI, pJ, pK, pL, c0, c1, pM, pN, c2, c3, pO, pP int64
	var c4, c5, pQ, pR, c6, c7, pS, pT, c8, c9, pU, pV, da, db, pW, pX int64
	var dc, dd, pY, pZ, de, df, p0, p1, dg, dh, p2, p3, di, dj, p4, p5 int64
	var dk, dl, p6, p7, dm, dn, p8, p9, do, dp, qa, qb, dq, dr, qc, qd int64
	var ak, ds, dt, qe, qf, qg, qh, du, dv, qi, qj, dw, dx, qk, ql, dy int64
	var dz, qm, qn, dA, dB, qo, qp, dC, dD, qq, qr, dE, dF, qs, qt, dG int64
	var dH, qu, qv, dI, dJ, qw, qx, dK, dL, qy, qz, dM, dN, qA, qB, dO int64
	var dP, qC, qD, dQ, dR, qE, qF, dS, dT, qG, qH, dU, dV, qI, qJ, dW int64
	var dX, qK, qL, dY, dZ, qM, qN, d0, d1, qO, qP, d2, d3, qQ, qR, d4 int64
	var d5, qS, qT, d6, d7, qU, qV, al, d8, d9, qW, qX, qY, qZ, ea, eb int64
	var q0, q1, ec, ed, q2, q3, ee, ef, q4, q5, eg, eh, q6, q7, ei, ej int64
	var q8, q9, ek, el, ra, rb, em, en, rc, rd, eo, ep, re, rf, eq, er int64
	var rg, rh, es, et, ri, rj, rk, rl, eu, ev, rm, rn, ro, rp, rq, rr int64
	var rs, rt, ru, rv, aY, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG int64
	var ew, ex, rH, rI, rJ, rK, ey, ez, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var eA, eB, eC, rT, rU, eD, eE, rV, rW, rX, rY, eF, eG, rZ, r0, r1 int64
	var r2, r3, r4, r5, r6, eH, eI, r7, r8, r9, sa, sb, sc, sd, se, sf int64
	var sg, eJ, eK, eL, sh, si, sj, sk, eM, eN, sl, sm, sn, so, eO, eP int64
	var sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, eQ, eR, sB, sC int64
	var sD, sE, aZ, sF, sG, eS, I, eT, eU, sH, sI, sJ, sK, sL, sM, sN int64
	var sO, sP, eV, eW, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1 int64
	var eX, eY, s2, s3, s4, s5, s6, s7, eZ, e0, s8, s9, ta, tb, e1, J int64
	var e2, e3, tc, td, te, tf, tg, th, ti, tj, tk, e4, e5, e6, e7, tl int64
	var tm, tn, to, tp, tq, e8, K, e9, fa, tr, ts, tt, tu, tv, tw, fb int64
	var tx, ty, tz, tA, tB, tC, tD, tE, u, fc, fd, fe, tF, tG, tH, tI int64
	var tJ, tK, tL, tM, tN, tO, ff, tP, tQ, tR, tS, tT, tU, fg, v, fh int64
	var fi, fj, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8 int64
	var w, fk, fl, fm, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk int64
	var ul, um, x, fn, fo, fp, un, uo, up, uq, ur, us, ut, uu, uv, uw int64
	var ux, uy, y, fq, fr, fs, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI int64
	var uJ, uK, uL, uM, z, ft, fu, fv, uN, uO, uP, uQ, uR, uS, uT, uU int64
	var uV, uW, uX, uY, uZ, u0, A, fw, fx, fy, u1, u2, u3, u4, u5, u6 int64
	var u7, u8, u9, va, a0, vb, vc, vd, ve, fz, fA, vf, vg, vh, vi, vj int64
	var vk, vl, vm, vn, vo, vp, vq, fB, fC, vr, vs, vt, vu, vv, vw, fD int64
	var fE, vx, vy, fF, vz, vA, vB, vC, vD, vE, vF, fG, fH, fI, vG, vH int64
	var fJ, fK, fL, vI, vJ, vK, vL, fM, fN, fO, vM, vN, fP, fQ, fR, vO int64
	var vP, vQ, vR, fS, a1, vS, vT, fT, L, fU, fV, vU, vV, vW, vX, vY int64
	var fW, fX, vZ, v0, v1, v2, am, fY, v3, v4, a2, v5, fZ, v6, v7, v8 int64
	var v9, f0, wa, wb, wc, wd, f1, we, wf, wg, wh, wi, wj, wk, wl, wm int64
	var f2, f3, wn, wo, wp, wq, wr, a3, ws, wt, wu, wv, f4, N, f5, f6 int64
	var ww, wx, wy, wz, wA, f7, wB, a4, wC, wD, wE, wF, wG, wH, wI, f8 int64
	var f9, wJ, wK, wL, wM, wN, a5, wO, wP, wQ, wR, ga, O, gb, gc, wS int64
	var wT, wU, wV, wW, gd, wX, a6, wY, wZ, w0, w1, w2, w3, w4, ge, gf int64
	var w5, w6, a7, w7, w8, gg, P, gh, gi, w9, xa, xb, xc, xd, xe, xf int64
	var xg, xh, gj, gk, gl, gm, xi, xj, xk, xl, xm, xn, xo, xp, gn, an int64
	var gp, gq, gr, xq, xr, xs, xt, gs, gt, xu, xv, ao, xw, xx, gu, Q int64
	var gv, gw, xy, xz, xA, xB, xC, xD, gx, xE, xF, xG, xH, gy, gz, xI int64
	var xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, gA, gB, xU, xV, xW int64
	var xX, xY, xZ, gC, gD, x0, x1, gE, gF, x2, x3, gG, gH, x4, x5, gI int64
	var x6, x7, x8, x9, ya, yb, yc, yd, ye, gJ, gK, gL, gM, yf, yg, yh int64
	var yi, yj, yk, gN, gO, yl, ym, gP, yn, yo, yp, yq, yr, ap, ys, yt int64
	var gQ, R, gR, gS, yu, yv, yw, yx, yy, yz, gT, yA, yB, yC, yD, yE int64
	var yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU int64
	var yV, yW, yX, gU, gV, yY, yZ, aq, y0, y1, gW, S, gX, gY, y2, y3 int64
	var y4, y5, y6, y7, gZ, y8, y9, g0, za, zb, zc, zd, ze, zf, zg, zh int64
	var zi, g1, g2, zj, zk, zl, zm, zn, zo, zp, zq, g3, g4, zr, zs, g5 int64
	var g6, zt, zu, g7, g8, zv, zw, g9, ha, zx, zy, hb, hc, zz, zA, zB int64
	var zC, ar, hd, he, zD, zE, zF, zG, hf, hg, zH, zI, as, hh, hi, zJ int64
	var zK, zL, zM, at, hj, hk, zN, zO, zP, zQ, hl, hm, zR, zS, hn, ho int64
	var zT, zU, hp, hq, zV, zW, hr, hs, ht, hu, hv, hw, hx, au, hy, G int64
	var hz, hA, hB, zX, s, zY, zZ, z0, z1, z2, z3, z4, z5, hC, hD, z6 int64
	var z7, z8, z9, Aa, Ab, hE, hF, hG, hH, hI, hJ, hK, av, hL, H, hM int64
	var hN, hO, Ac, t, Ad, Ae, Af, Ag, hP, hQ, Ah, Ai, Aj, Ak, hR, hS int64
	var Al, Am, aw, An, Ao, hT, T, hU, hV, Ap, Aq, Ar, As, At, Au, hW int64
	var Av, Aw, Ax, Ay, Az, AA, hX, hY, AB, AC, AD, AE, AF, AG, AH, AI int64
	var AJ, AK, hZ, h0, AL, AM, AN, AO, AP, AQ, AR, AS, h1, h2, AT, AU int64
	var h3, h4, AV, AW, AX, AY, h5, h6, h7, AZ, A0, h8, h9, A1, A2, ia int64
	var ib, A3, A4, ax, ic, id, A5, A6, A7, A8, ay, ie, ig, A9, Ba, Bb int64
	var Bc, az, ih, ii, Bd, Be, Bf, Bg, ij, ik, Bh, Bi, il, Bj, Bk, im int64
	var Bl, Bm, in, U, io, ip, Bn, Bo, Bp, Bq, Br, Bs, iq, Bt, Bu, Bv int64
	var Bw, ir, is, it, iu, Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG, iv int64
	var BH, BI, BJ, BK, BL, iw, ix, BM, BN, BO, BP, iy, iz, BQ, BR, BS int64
	var BT, iA, iB, BU, BV, BW, BX, iC, iD, BY, BZ, B0, B1, iE, B2, B3 int64
	var B4, iF, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci int64
	var iG, Cj, Ck, Cl, Cm, iH, iI, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, iJ int64
	var Cv, a8, iK, iL, iM, iN, Cw, Cx, Cy, Cz, iO, a9, CA, CB, iP, ba float64
	var CC, CD, iQ, iR, CE, CF, CG, CH, CI, CJ, CK, CL, CM, iS, CN, CO float64
	var CP, CQ, CR, CS, CT, CU, iT, iU, iV, CV, CW, iW, iX, iY, iZ, i0 float64
	var CX, CY, i1, i2, i3, CZ, C0, C1, i4, bb, C2, C3, C4, C5, C6, C7 float64
	var C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk, B, C, Dl float64
	var Dm, Dn, i5, bc, Do, i6, i7, Dp, Dq, Dr, Ds, Dt, i8, i9, Du float64
	ja = m.G0
	b = ja - 13200
	m.G0 = b
	if 33030144 <= uint32(b+11136) {
		goto R
	}
	jb = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(jb-(b+11136)) < 131073 {
		goto R
	}
	Fn935(m, b+11136)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
R:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = d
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
	r = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if r|128 != 195 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[27]))
	Cv = *(*float64)(unsafe.Add(a, uint32(l7)))
	c = ac + base.I32_trunc_sat_f64_u(Cv)
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	switch jd + -2 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	case 4:
		goto aJ
	case 5:
		goto aK
	case 6:
		goto aL
	case 7:
		goto aM
	case 8:
		goto aN
	case 9:
		goto aO
	case 10:
		goto aP
	case 11:
		goto aQ
	case 12:
		goto aR
	case 13:
		goto aS
	default:
	case 19:
		goto aT
	case 21:
		goto aU
	case 22:
		goto aV
	case 23:
		goto aW
	case 28:
		goto aX
	}
b:
	o4 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if o4 != 72 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 1
	o5 = *(*int32)(unsafe.Add(a, _consts[27]))
	Dr = *(*float64)(unsafe.Add(a, uint32(l7)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5+base.I32_trunc_sat_f64_u(Dr))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(o6)
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4611686018427387904
	iv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iv
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if BH != iv {
		goto a0
	}
	Ds = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.F64_gt(Ds, float64(2)) != 0 {
		goto S
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(l2)
	pi = *(*int32)(unsafe.Add(a, _consts[27]))
	cG = pi + l2
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[28]))))
	Dt = *(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iE
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B4
	Fn1711(m, b+11072, b+80, b+64)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if 1 < uint64(iF+-1) {
		goto a1
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	i9 = float64(0)
	if base.F64_gt(i8, i9)|base.F64_lt(i8, i9) != 1 {
		goto C
	}
T:
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Cg
	Fn843(m, b+13184, l2, b+32, b+16, b)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(l2)
	pp = 0
	cH = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(cH+l2)+904)) = 4607182418800017408
	Du = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	pq = 2
	*(*uint8)(unsafe.Add(a, uint32(cH+base.I32_trunc_sat_f64_u(Du))+912)) = uint8(pq)
	pr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pr == pp {
		goto a2
	}
	Ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Cu
e:
	m.G0 = b + 13200
	return
a:
	return
h:
	Cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Cm
	Fn2643(m, b+11088, b+384, 93352, 1182608)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iH
	Cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Cq
	Fn1713(m, b+13184, b+368, b+352, b+336)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Cs
	goto c
d:
	il = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(il+-1) {
		goto a3
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(l8)))
	i7 = float64(0)
	if base.F64_gt(i6, i7)|base.F64_lt(i6, i7) == 1 {
		goto U
	}
	goto h
a4:
	ij = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ij
	ik = 4681072348965634048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ik
	Bh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Bi
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ij
	oU = Fn2625(m, b+544, b+528)
	a = m.M
	if oU == 0 {
		goto b
	}
	goto d
a5:
	h6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = h6
	h7 = 4681088841640050688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h7
	AZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = A0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h6
	oO = Fn2625(m, b+2224, b+2208)
	a = m.M
	if oO != 0 {
		goto a6
	}
	h8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = h8
	h9 = 4681089941151678464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h9
	A1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = A2
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h8
	oP = Fn2625(m, b+2128, b+2112)
	a = m.M
	if oP != 0 {
		goto a7
	}
	ia = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ia
	ib = 4681091040663306240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ib
	A3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = A4
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ia
	oQ = Fn2625(m, b+2032, b+2016)
	a = m.M
	if oQ == 0 {
		goto b
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ax
	ic = 4681381861488852992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ic
	id = 4681392856605130752
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ax
	A5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = A6
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ax
	A7 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = A8
	Fn845(m, b+13184, b+2000, b+1984, b+1968, b+1952)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto c
V:
	oN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if oN == 0 {
		goto a8
	}
	AX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = AY
	goto e
a9:
	h1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = h1
	h2 = 4681087742128422912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = h2
	AT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = AU
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h1
	oL = Fn2625(m, b+1872, b+1856)
	a = m.M
	if oL != 0 {
		goto d
	}
	h3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = h3
	h4 = 4681092140174934016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = h4
	AV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = AW
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = h3
	oM = Fn2625(m, b+1840, b+1824)
	a = m.M
	if oM == 0 {
		goto b
	}
	goto V
W:
	aw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if aw == 0 {
		goto k
	}
	if aw != 7 {
		goto ba
	}
	Dl = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(Dl) == 0 {
		goto k
	}
ba:
	cA = base.I32_wrap_i64(aw)
	if cA != 33 {
		goto bb
	}
	An = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = Ao
	oA = 0
	oB = m.G0
	p = oB - 48
	m.G0 = p
	cB = *(*int32)(unsafe.Add(a, _consts[27]))
	Dm = *(*float64)(unsafe.Add(a, uint32(b+4080)))
	aV = cB + base.I32_trunc_sat_f64_u(Dm)
	oC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if oC == oA {
		goto bc
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if oD != 0 {
		goto bd
	}
bc:
	hT = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = hT
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = hT
l:
	hV = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = hV
	Ap = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = Ap
	cC = base.I32_wrap_i64(hV)
	if cC == 33 {
		goto be
	}
	if cC != 6 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 4665034322607079424
X:
	m.G0 = p + 48
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = As
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = At
	oF = Fn2624(m, b+4064, 7560, 8)
	a = m.M
	Au = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	bc = base.F64_convert_i32_s(oF)
	hW = Au
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bc
	if base.F64_ne(bc, float64(0)) != 0 {
		goto k
	}
	if hW&4294967295 == 5 {
		goto k
	}
	Av = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Aw
	Fn1477(m, b+13184, b+4048)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	Do = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(Do, float64(0)) != 0 {
		goto bh
	}
k:
	Ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = AA
	Fn2643(m, b+11088, b+3952, 93352, 1183040)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = hX
	AB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = AE
	Fn1713(m, b+13184, b+3936, b+3920, b+3904)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AG
	goto c
bi:
	hR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = hR
	hS = 4681107533337722880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = hS
	Al = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = Am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hR
	oz = Fn2625(m, b+4512, b+4496)
	a = m.M
	if oz == 0 {
		goto b
	}
	goto W
bj:
	hP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = hP
	hQ = 4681154262581903360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = hQ
	Ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Ai
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hP
	Aj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Aj
	Ak = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Ak
	Fn844(m, b+13184, b+832, b+816, b+800)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	goto c
D:
	ct = 72
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[57]))))
	aT = cu * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[58])))
	oo = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[59])))
	if uint32(oo) <= uint32(ah) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[58]))) = ah + cv
	op = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(op+int32(uint32(ah)>>4)))) = uint8(ct)
	ab = ah
bl:
	ai = ac + ab
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ab + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	hE = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hE
	hF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = hE
	C = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	hH = hG + -1
	if 3 < uint64(hH) {
		goto E
	}
	switch base.I32_wrap_i64(hH) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto bm
	}
	hI = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(hI) {
		goto bn
	}
	hJ = hI
bo:
	av = hJ
Y:
	ot = 0
	ou = *(*int32)(unsafe.Add(a, _consts[27]))
	cz = ou + ab
	*(*int32)(unsafe.Add(a, uint32(cz))) = 1
	if av == 0 {
		goto bp
	}
	hL = av
bq:
	*(*int64)(unsafe.Add(a, uint32(cz+ot)+16)) = hL
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	hM = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = H
	hN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = hN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = base.F64_convert_i32_u(ab)
	hO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = hO
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Ac
	Fn798(m, b+11104, b+6960, b+6944, b+6928, b+6912)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = t
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = Ae
	Fn1015(m, b+8896, b+6896, b+6880, b+6864, b+6848)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = Ag
	Fn2530(m, b+6832)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = z5
	Fn2643(m, b+11088, b+3216, 93352, 1182968)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hC
	z6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = z9
	Fn1713(m, b+13184, b+3200, b+3184, b+3168)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Ab
	goto c
br:
	Fn2532(m, 42, 67560)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn2532(m, 42, 67560)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn2532(m, 42, 67560)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cm = 72
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[57]))))
	aR = cn * 12
	af = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[58])))
	n9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[59])))
	if uint32(n9) <= uint32(af) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[58]))) = af + co
	oa = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(oa+int32(uint32(af)>>4)))) = uint8(cm)
	aa = af
bv:
	ag = ac + aa
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	hr = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = hr
	hs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = hr
	B = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	hu = ht + -1
	if 3 < uint64(hu) {
		goto F
	}
	switch base.I32_wrap_i64(hu) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto bw
	}
	hv = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(hv) {
		goto bx
	}
	hw = hv
by:
	au = hw
aa:
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[27]))
	cs = of + aa
	*(*int32)(unsafe.Add(a, uint32(cs))) = 1
	if au == 0 {
		goto bz
	}
	hy = au
bA:
	*(*int64)(unsafe.Add(a, uint32(cs+oe)+16)) = hy
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = G
	hz = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = G
	hA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = hA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = base.F64_convert_i32_u(aa)
	hB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = hB
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = zX
	Fn798(m, b+11104, b+7200, b+7184, b+7168, b+7152)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = s
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = zZ
	Fn1015(m, b+8752, b+7136, b+7120, b+7104, b+7088)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = z1
	Fn2530(m, b+7072)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn2532(m, 42, 67560)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	hp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = hp
	hq = 4681082244570284032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = hq
	zV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = zW
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hp
	n7 = Fn2625(m, b+1904, b+1888)
	a = m.M
	if n7 == 0 {
		goto a9
	}
	goto c
bD:
	hn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = hn
	ho = 4681067950919122944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ho
	zT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = zU
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hn
	n6 = Fn2625(m, b+864, b+848)
	a = m.M
	if n6 != 0 {
		goto bj
	}
	goto b
bE:
	hl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = hl
	hm = 4681118528454000640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = hm
	zR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = zS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = hl
	n5 = Fn2625(m, b+6784, b+6768)
	a = m.M
	if n5 == 0 {
		goto b
	}
	goto V
bF:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = at
	hj = 4681393956116758528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = hj
	hk = 4681396704895827968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = at
	zN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = zO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = at
	zP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = zQ
	Fn845(m, b+13184, b+4416, b+4400, b+4384, b+4368)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto c
bG:
	hf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = hf
	hg = 4681114130407489536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = hg
	zH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = zI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = hf
	n2 = Fn2625(m, b+6624, b+6608)
	a = m.M
	if n2 == 0 {
		goto b
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = as
	hh = 4681381861488852992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = hh
	hi = 4681391757093502976
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = as
	zJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = zK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = as
	zL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = zM
	Fn845(m, b+13184, b+6592, b+6576, b+6560, b+6544)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto c
bH:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ar
	hd = 4681381861488852992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = hd
	he = 4681386259535364096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = ar
	zD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = zE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = he
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = ar
	zF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = zG
	Fn845(m, b+13184, b+7600, b+7584, b+7568, b+7552)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto c
bI:
	g5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = g5
	g6 = 4681100936267956224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = g6
	zt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = zu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = g5
	nX = Fn2625(m, b+4256, b+4240)
	a = m.M
	if nX == 0 {
		goto b
	}
	g7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = g7
	g8 = 4680872237849378816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = g7
	zv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = zw
	Fn289(m, b+13184, l2, b+4224, b+4208)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	g9 = 4680879934430773248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = g9
	ha = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = ha
	zx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = zy
	Fn289(m, b+13184, l2, b+4192, b+4176)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	hb = 4681100936267956224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = hb
	hc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = hc
	zz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = zA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = hc
	zB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = zC
	Fn843(m, b+13184, l2, b+4160, b+4144, b+4128)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto c
bJ:
	g3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = g3
	g4 = 4681099836756328448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = g4
	zr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = zs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = g3
	nW = Fn2625(m, b+4112, b+4096)
	a = m.M
	if nW == 0 {
		goto b
	}
	goto W
m:
	aq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if aq == 0 {
		goto g
	}
	if aq != 7 {
		goto bK
	}
	Dg = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(Dg) == 0 {
		goto g
	}
bK:
	cj = base.I32_wrap_i64(aq)
	if cj != 33 {
		goto bL
	}
	y0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = y1
	nL = 0
	nM = m.G0
	o = nM - 48
	m.G0 = o
	ck = *(*int32)(unsafe.Add(a, _consts[27]))
	Dh = *(*float64)(unsafe.Add(a, uint32(b+3376)))
	aP = ck + base.I32_trunc_sat_f64_u(Dh)
	nN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if nN == nL {
		goto bM
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if nO != 0 {
		goto bN
	}
bM:
	gW = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = gW
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = gW
n:
	gY = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gY
	y2 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = y2
	cl = base.I32_wrap_i64(gY)
	if cl == 33 {
		goto bO
	}
	if cl != 6 {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = 4665034322607079424
ab:
	m.G0 = o + 48
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = y6
	nQ = Fn2624(m, b+3360, 7560, 8)
	a = m.M
	y7 = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	aQ = base.B2i32(nQ == 0)
	gZ = y7
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(aQ)
	if aQ == 0 {
		goto g
	}
	if gZ&4294967295 == 5 {
		goto g
	}
	y8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = y9
	Fn1477(m, b+13184, b+3344)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	Dj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_ne(Dj, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4607182418800017408
	g0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g0
	za = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if za != g0 {
		goto bR
	}
	Dk = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.F64_ge(Dk, float64(1)) != 0 {
		goto ac
	}
	goto g
bS:
	gU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = gU
	gV = 4681095438709817344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gV
	yY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = gU
	nK = Fn2625(m, b+3664, b+3648)
	a = m.M
	if nK == 0 {
		goto b
	}
	goto m
ad:
	gG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = gG
	gH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gG
	x4 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = x5
	Y = b + 1504
	V = b + 1488
	nu = m.G0
	E = nu - 32
	m.G0 = E
	gI = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if gI != 1 {
		goto bT
	}
	x6 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	C5 = *(*float64)(unsafe.Add(a, uint32(Y)))
	C6 = *(*float64)(unsafe.Add(a, uint32(V)))
	ad = base.B2i32(x6 == 1) & base.F64_eq(C5, C6)
G:
	m.G0 = E + 32
	if ad == 0 {
		goto bU
	}
	yb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ye
	Fn2643(m, b+11088, b+1472, 86200, 1182680)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gK
	gL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gL
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gK
	yf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	yi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = yi
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = yh
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gL
	Fn1720(m, b+13184, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = yk
	goto c
bV:
	gE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = gE
	gF = 4681048709465636864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = gF
	x2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = x3
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = gE
	nt = Fn2625(m, b+3888, b+3872)
	a = m.M
	if nt == 0 {
		goto b
	}
	goto ad
bW:
	gC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = gC
	gD = 4681071249454006272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = gD
	x0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gC
	ns = Fn2625(m, b+1088, b+1072)
	a = m.M
	if ns == 0 {
		goto b
	}
	goto d
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if ao == 0 {
		goto o
	}
	if ao != 7 {
		goto bX
	}
	C2 = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(C2) == 0 {
		goto o
	}
bX:
	b9 = base.I32_wrap_i64(ao)
	if b9 != 33 {
		goto bY
	}
	xw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = xx
	ni = 0
	nj = m.G0
	l = nj - 48
	m.G0 = l
	ca = *(*int32)(unsafe.Add(a, _consts[27]))
	C3 = *(*float64)(unsafe.Add(a, uint32(b+2640)))
	aL = ca + base.I32_trunc_sat_f64_u(C3)
	nk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if nk == ni {
		goto bZ
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if nl != 0 {
		goto b0
	}
bZ:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = gu
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gu
p:
	gw = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gw
	xy = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = xy
	cb = base.I32_wrap_i64(gw)
	if cb == 33 {
		goto b1
	}
	if cb != 6 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = 4665034322607079424
ae:
	m.G0 = l + 48
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = xC
	nn = Fn2624(m, b+2624, 7560, 8)
	a = m.M
	xD = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	aM = base.B2i32(nn == 0)
	gx = xD
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(aM)
	if aM == 0 {
		goto o
	}
	if gx&4294967295 == 5 {
		goto o
	}
	xE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = xH
	Fn2643(m, b+11088, b+2608, 86200, 1182392)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gz
	xI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = xN
	Fn1720(m, b+13184, b+2592, b+2576, b+2560, b+2544)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xP
	goto c
b4:
	gs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = gs
	gt = 4681085543105167360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = gt
	xu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = xv
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gs
	nh = Fn2625(m, b+2672, b+2656)
	a = m.M
	if nh == 0 {
		goto b
	}
	goto f
b5:
	ge = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = ge
	gf = 4681084443593539584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = gf
	w5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = w6
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ge
	m4 = Fn2625(m, b+2464, b+2448)
	a = m.M
	if m4 == 0 {
		goto a5
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if a7 == 0 {
		goto q
	}
	if a7 != 7 {
		goto b6
	}
	CZ = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(CZ) == 0 {
		goto q
	}
b6:
	b6 = base.I32_wrap_i64(a7)
	if b6 != 33 {
		goto b7
	}
	w7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = w8
	m5 = 0
	m6 = m.G0
	k = m6 - 48
	m.G0 = k
	b7 = *(*int32)(unsafe.Add(a, _consts[27]))
	C0 = *(*float64)(unsafe.Add(a, uint32(b+2432)))
	aK = b7 + base.I32_trunc_sat_f64_u(C0)
	m7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if m7 == m5 {
		goto b8
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if m8 != 0 {
		goto b9
	}
b8:
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = gg
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gg
r:
	gi = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gi
	w9 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = w9
	b8 = base.I32_wrap_i64(gi)
	if b8 == 33 {
		goto ca
	}
	if b8 != 6 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = 4665034322607079424
af:
	m.G0 = k + 48
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = xd
	na = Fn2624(m, b+2416, 7560, 8)
	a = m.M
	bb = base.F64_convert_i32_s(na)
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bb
	if base.F64_ne(bb, float64(0)) != 0 {
		goto q
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	switch nb + -2 {
	case 0, 3:
		goto q
	default:
	}
	xk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = xl
	Fn847(m, l7, l2, b+2400)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	xm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = xp
	Fn2643(m, b+11104, b+2384, 96680, 1182320)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	gn = 4681381861488852992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = gn
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = an
	gp = 4681379112709783552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = an
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gq
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = xr
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gp
	xs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = xt
	Fn2470(m, b+13184, b+2368, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	goto c
cd:
	f8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = f8
	f9 = 4681104234802839552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = f9
	wJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = wK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = f8
	mS = Fn2625(m, b+4720, b+4704)
	a = m.M
	if mS == 0 {
		goto b
	}
	wL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wN
	a5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a5
	if 1 < uint64(a5+-1) {
		goto ce
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(l8)))
	i0 = float64(0)
	if base.F64_gt(iZ, i0)|base.F64_lt(iZ, i0) == 1 {
		goto ag
	}
H:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wY
	if 1 < uint64(a6+-1) {
		goto cf
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	i2 = float64(0)
	if base.F64_gt(i1, i2)|base.F64_lt(i1, i2) == 1 {
		goto ah
	}
I:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if m2 == 0 {
		goto br
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = w4
	Fn1562(m, b+11072, b+4624, 92664, b+4608, 1182176, 1)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto c
cg:
	f2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = f2
	f3 = 4681070149942378496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = f3
	wn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f2
	mG = Fn2625(m, b+1056, b+1040)
	a = m.M
	if mG == 0 {
		goto b
	}
	wp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wr
	a3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	if 1 < uint64(a3+-1) {
		goto ch
	}
	iU = *(*float64)(unsafe.Add(a, uint32(l8)))
	iV = float64(0)
	if base.F64_gt(iU, iV)|base.F64_lt(iU, iV) == 1 {
		goto ai
	}
J:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a4
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wC
	if 1 < uint64(a4+-1) {
		goto ci
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	iX = float64(0)
	if base.F64_gt(iW, iX)|base.F64_lt(iW, iX) == 1 {
		goto aj
	}
K:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if mQ == 0 {
		goto bs
	}
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = wI
	Fn1562(m, b+11072, b+960, 92168, b+944, 1182104, 1)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto c
cj:
	a1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if a1 == 0 {
		goto c
	}
	if a1 != 7 {
		goto ck
	}
	CK = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(CK) == 0 {
		goto c
	}
ck:
	aG = base.I32_wrap_i64(a1)
	if aG != 33 {
		goto cl
	}
	vS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = vT
	mt = 0
	mu = m.G0
	h = mu - 48
	m.G0 = h
	bS = *(*int32)(unsafe.Add(a, _consts[27]))
	CL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	aH = bS + base.I32_trunc_sat_f64_u(CL)
	mv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if mv == mt {
		goto cm
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if mw != 0 {
		goto cn
	}
cm:
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fT
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = fT
s:
	fV = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fV
	vU = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = vU
	bT = base.I32_wrap_i64(fV)
	if bT == 33 {
		goto co
	}
	if bT != 6 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = 4665034322607079424
ak:
	m.G0 = h + 48
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = vY
	bU = Fn2624(m, b+7296, 7576, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	if bU != 0 {
		goto cq
	}
	iS = float64(1)
cr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iS
	if bU != 0 {
		goto al
	}
	goto D
cs:
	fN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = fN
	fO = 4681115229919117312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = fO
	vM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = fN
	mq = Fn2625(m, b+6688, b+6672)
	a = m.M
	if mq == 0 {
		goto b
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if fP == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	CJ = *(*float64)(unsafe.Add(a, uint32(l8)))
	bR = base.B2i32(fP != 7) | base.B2i32(base.I32_trunc_sat_f64_u(CJ) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(bR)
	if bR != 1 {
		goto am
	}
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = fQ
	fR = 4681222982058639360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = fQ
	vO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = vP
	Fn289(m, b+13184, l2, b+6656, b+6640)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
am:
	ms = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ms == 0 {
		goto ct
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vR
	goto e
cu:
	fH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = fH
	fI = 4681069050430750720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = fI
	vG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fH
	mn = Fn2625(m, b+928, b+912)
	a = m.M
	if mn == 0 {
		goto b
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if fJ == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	CI = *(*float64)(unsafe.Add(a, uint32(l8)))
	bQ = base.B2i32(fJ != 7) | base.B2i32(base.I32_trunc_sat_f64_u(CI) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(bQ)
	if bQ != 1 {
		goto an
	}
	fK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = fK
	fL = 4680884332477284352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fK
	vI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = vJ
	Fn289(m, b+13184, l2, b+896, b+880)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
an:
	mp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if mp == 0 {
		goto cv
	}
	vK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vL
	goto e
cw:
	fD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = fD
	fE = 4681098737244700672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = fE
	vx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = vy
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fD
	mj = Fn2625(m, b+3824, b+3808)
	a = m.M
	if mj == 0 {
		goto b
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if fF == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	CG = *(*float64)(unsafe.Add(a, uint32(l8)))
	bO = base.B2i32(fF != 7) | base.B2i32(base.I32_trunc_sat_f64_u(CG) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(bO)
	if bO != 1 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(l2)
	bP = ac + l2
	vz = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vz
	CH = *(*float64)(unsafe.Add(a, uint32(bP)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = CH
	mk = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if mk == 0 {
		goto bB
	}
	vA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = vD
	Fn1562(m, b+11072, b+3792, 93920, b+3776, 1156328, 1)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
ao:
	mm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if mm == 0 {
		goto cx
	}
	vE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vF
	goto e
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if bD != 33 {
		goto cy
	}
	ta = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = tb
	ll = 0
	lm = m.G0
	f = lm - 48
	m.G0 = f
	bE = *(*int32)(unsafe.Add(a, _consts[27]))
	CA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	aE = bE + base.I32_trunc_sat_f64_u(CA)
	ln = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ln == ll {
		goto cz
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if lo != 0 {
		goto cA
	}
cz:
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = e1
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = e1
t:
	e3 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = e3
	tc = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = tc
	bF = base.I32_wrap_i64(e3)
	if bF == 33 {
		goto cB
	}
	if bF != 6 {
		goto cC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = 4665034322607079424
aq:
	m.G0 = f + 48
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = tg
	lq = Fn2624(m, b+6352, 7560, 8)
	a = m.M
	ba = base.F64_convert_i32_s(lq)
cD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ba
	if base.F64_eq(ba, float64(0)) != 0 {
		goto cE
	}
	th = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = tk
	Fn2643(m, b+11088, b+4992, 86200, 1155608)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	e4 = 4681166906965622784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e6
	e7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = e6
	tl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	to = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = to
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = e4
	Fn1720(m, b+13184, b+4976, b+4960, b+4944, b+4928)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto c
cF:
	eZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = eZ
	e0 = 4679816156930899968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = e0
	s8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = eZ
	lk = Fn2625(m, b+6400, b+6384)
	a = m.M
	if lk == 0 {
		goto b
	}
	goto ap
L:
	sr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ss
	aC = 0
	k3 = Fn2624(m, b+3088, aC, aC)
	a = m.M
	if k3 == aC {
		goto ar
	}
	st = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = st
	su = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = su
	k4 = Fn2624(m, b+3072, 93472, 1)
	a = m.M
	if k4 == 0 {
		goto cG
	}
	sv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = sw
	k5 = Fn2624(m, b+3056, 88152, 4)
	a = m.M
	if k5 != 0 {
		goto ar
	}
cG:
	sx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = sA
	Fn2643(m, b+11104, b+3040, 93352, 1155320)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eQ
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = sE
	Fn1713(m, b+13184, b+3024, b+3008, b+2992)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	goto c
cH:
	eO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = eO
	eP = 4680800769593573376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = eP
	sp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eO
	k2 = Fn2625(m, b+3120, b+3104)
	a = m.M
	if k2 == 0 {
		goto b
	}
	goto L
cI:
	eK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = eK
	eL = 4679814507663458304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = eL
	sh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = si
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eK
	kZ = Fn2625(m, b+3536, b+3520)
	a = m.M
	if kZ == 0 {
		goto b
	}
	sj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = sk
	k0 = Fn2624(m, b+3504, 7576, 6)
	a = m.M
	if k0 != 0 {
		goto L
	}
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = eM
	eN = 4679814507663458304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = eN
	sl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eM
	sn = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = so
	Fn844(m, b+13184, b+3488, b+3472, b+3456)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	goto c
cJ:
	eH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = eH
	eI = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = eI
	r7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = eH
	kW = Fn2625(m, b+4592, b+4576)
	a = m.M
	if kW == 0 {
		goto bi
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = sd
	se = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = se
	Fn625(m, b+13184, l2, b+4560, b+4544, b+4528)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kY == 0 {
		goto cK
	}
	sf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sg
	goto e
i:
	r1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = r6
	Fn844(m, b+13184, b+2752, b+2736, b+2720)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	goto c
cL:
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = eF
	eG = 4681093239686561792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = eG
	rZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eF
	kU = Fn2625(m, b+2784, b+2768)
	a = m.M
	if kU == 0 {
		goto b
	}
	goto i
cM:
	eB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = eB
	eC = 4681081145058656256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = eC
	rT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = rU
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eB
	kS = Fn2625(m, b+1808, b+1792)
	a = m.M
	if kS == 0 {
		goto b
	}
	eD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = eD
	eE = 4681153163070275584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = eE
	rV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eD
	rX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = rY
	Fn844(m, b+13184, b+1776, b+1760, b+1744)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto c
cN:
	eu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = eu
	ev = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ev
	rm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eu
	kJ = Fn2625(m, b+784, b+768)
	a = m.M
	if kJ == 0 {
		goto a4
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if bw&-129 != 67 {
		goto cO
	}
	ro = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rp
	kK = Fn2624(m, b+640, 88272, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	a8 = base.F64_convert_i32_s(kK)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a8
	iK = float64(0)
	if base.F64_gt(a8, iK)|base.F64_lt(a8, iK) != 0 {
		goto cP
	}
	rq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rr
	bx = Fn2624(m, b+624, 93288, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(bx)
	if bx == 0 {
		goto cQ
	}
	rs = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rt
	by = 0
	kL = Fn2624(m, b+608, by, by)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(kL)
cQ:
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = rv
cP:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rw
	if 1 < uint64(aY+-1) {
		goto cR
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	iM = float64(0)
	if base.F64_gt(iL, iM)|base.F64_lt(iL, iM) != 1 {
		goto M
	}
	goto c
aF:
	if r != 195 {
		goto cS
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bv = kF
cT:
	if bv != 105 {
		goto b
	}
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = eq
	er = 4681146566000508928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = er
	rg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = rh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = eq
	kH = Fn2625(m, b+7968, b+7952)
	a = m.M
	if kH == 0 {
		goto b
	}
	es = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = es
	et = 4681146566000508928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = et
	ri = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = es
	rk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = rl
	Fn843(m, b+13184, l2, b+7936, b+7920, b+7904)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto c
aT:
	if r != 195 {
		goto cU
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bu = kC
cV:
	if bu != 100 {
		goto b
	}
	eo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = eo
	ep = 4681144366977253376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = ep
	re = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = eo
	kE = Fn2625(m, b+7888, b+7872)
	a = m.M
	if kE != 0 {
		goto d
	}
	goto b
aQ:
	if r != 195 {
		goto cW
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bt = kz
cX:
	if bt != 112 {
		goto b
	}
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = em
	en = 4681142717709811712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = en
	rc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = rd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = em
	kB = Fn2625(m, b+7856, b+7840)
	a = m.M
	if kB != 0 {
		goto f
	}
	goto b
aW:
	if r != 195 {
		goto cY
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bs = kw
cZ:
	if bs != 101 {
		goto b
	}
	ek = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = ek
	el = 4681140518686556160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = el
	ra = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = ek
	ky = Fn2625(m, b+7824, b+7808)
	a = m.M
	if ky != 0 {
		goto f
	}
	goto b
aS:
	if r != 195 {
		goto c0
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	br = ks
c1:
	switch br&65535 + -97 {
	case 0:
		goto c2
	default:
		goto b
	case 2:
		goto c3
	}
aR:
	if r != 195 {
		goto c4
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bq = kn
c5:
	switch bq&65535 + -99 {
	case 0:
		goto c6
	case 1:
		goto c7
	default:
		goto b
	case 3:
		goto c8
	}
aP:
	if r != 195 {
		goto c9
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bo = kh
da:
	bp = bo & 65535
	if bp == 120 {
		goto db
	}
	if bp != 100 {
		goto b
	}
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = d2
	d3 = 4681128973814464512
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = d3
	qQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = d2
	kj = Fn2625(m, b+7440, b+7424)
	a = m.M
	if kj == 0 {
		goto b
	}
	goto c
aV:
	if r != 195 {
		goto dc
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bn = ke
dd:
	if bn != 115 {
		goto b
	}
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = d0
	d1 = 4681126774791208960
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = d1
	qO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = d0
	kg = Fn2625(m, b+7408, b+7392)
	a = m.M
	if kg == 0 {
		goto b
	}
	goto c
aX:
	if r != 195 {
		goto de
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bm = kb
df:
	if bm != 115 {
		goto b
	}
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = dY
	dZ = 4681124026012139520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = dZ
	qM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = dY
	kd = Fn2625(m, b+7376, b+7360)
	a = m.M
	if kd == 0 {
		goto b
	}
	goto c
aU:
	if r != 195 {
		goto dg
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bl = j7
dh:
	if bl != 100 {
		goto b
	}
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = dU
	dV = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = dV
	qI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = dU
	j9 = Fn2625(m, b+7344, b+7328)
	a = m.M
	if j9 != 0 {
		goto cj
	}
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = dW
	dX = 4681121826988883968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = dX
	qK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = qL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = dW
	ka = Fn2625(m, b+6816, b+6800)
	a = m.M
	if ka != 0 {
		goto d
	}
	goto b
aO:
	if r != 195 {
		goto di
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bk = j3
dj:
	switch bk&65535 + -97 {
	case 0:
		goto dk
	default:
		goto b
	case 14:
		goto cs
	case 15:
		goto dl
	case 19:
		goto bE
	}
aN:
	if r != 195 {
		goto dm
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bj = jY
dn:
	switch bj&65535 + -102 {
	case 0:
		goto do
	default:
		goto b
	case 8:
		goto dp
	case 13:
		goto dq
	case 18:
		goto bG
	}
aJ:
	if r != 195 {
		goto dr
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bi = jT
ds:
	switch bi&65535 + -97 {
	case 0:
		goto cF
	default:
		goto b
	case 7:
		goto dt
	case 18:
		goto du
	}
aI:
	if r != 195 {
		goto dv
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bh = jM
dw:
	switch bh&65535 + -97 {
	case 0:
		goto dx
	default:
		goto b
	case 3:
		goto dy
	case 8:
		goto dz
	case 12:
		goto cd
	case 18:
		goto cJ
	case 21:
		goto dA
	case 22:
		goto dB
	}
aK:
	if r != 195 {
		goto dC
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bg = jF
dD:
	switch bg&65535 + -99 {
	case 0:
		goto bV
	case 1:
		goto dE
	default:
		goto b
	case 12:
		goto cw
	case 13:
		goto bI
	case 15:
		goto bJ
	case 19:
		goto dF
	case 21:
		goto dG
	}
aH:
	if r != 195 {
		goto dH
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bf = jw
dI:
	switch bf&65535 + -99 {
	case 0:
		goto bS
	case 1:
		goto cI
	default:
		goto b
	case 5:
		goto dJ
	case 9:
		goto dK
	case 12:
		goto dL
	case 15:
		goto dM
	case 16:
		goto dN
	}
aG:
	if r != 195 {
		goto dO
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	be = jt
dP:
	switch be&65535 + -100 {
	case 0:
		goto cL
	default:
		goto b
	case 14:
		goto dQ
	case 15:
		goto cH
	}
aM:
	if r != 195 {
		goto dR
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bd = jp
dS:
	switch bd&65535 + -97 {
	case 0:
		goto dT
	default:
		goto b
	case 2:
		goto cM
	case 3:
		goto b4
	case 5:
		goto dU
	case 8:
		goto bC
	case 23:
		goto b5
	}
aL:
	if r != 195 {
		goto dV
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aA = je
dW:
	switch aA + -97 {
	case 0:
		goto bW
	default:
		goto b
	case 2:
		goto cN
	case 3:
		goto dX
	case 12:
		goto cg
	case 13:
		goto dY
	case 14:
		goto cu
	case 17:
		goto dZ
	case 18:
		goto d0
	case 19:
		goto bD
	case 23:
		goto as
	}
dV:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aA = jf
	goto dW
as:
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = cW
	cX = 4681080045547028480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = cX
	pG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cW
	jn = Fn2625(m, b+1184, b+1168)
	a = m.M
	if jn == 0 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = aj
	cY = 4681393956116758528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = cY
	cZ = 4681398903919083520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = aj
	pI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	pK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = pL
	Fn845(m, b+13184, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto c
at:
	if aA != 120 {
		goto b
	}
	goto as
dX:
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = cS
	cT = 4680798570570317824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = cT
	pC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cS
	jl = Fn2625(m, b+1568, b+1552)
	a = m.M
	if jl != 0 {
		goto d
	}
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = cU
	cV = 4681078946035400704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = cV
	pE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cU
	jm = Fn2625(m, b+1536, b+1520)
	a = m.M
	if jm != 0 {
		goto ad
	}
	goto at
d0:
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = cQ
	cR = 4681077846523772928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = cR
	pA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cQ
	jk = Fn2625(m, b+1728, b+1712)
	a = m.M
	if jk == 0 {
		goto at
	}
	goto d
dZ:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = cK
	cL = 4681074547988889600
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = cL
	pu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cK
	jh = Fn2625(m, b+1696, b+1680)
	a = m.M
	if jh != 0 {
		goto d
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = cM
	cN = 4681075647500517376
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = cN
	pw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cM
	ji = Fn2625(m, b+1664, b+1648)
	a = m.M
	if ji != 0 {
		goto d
	}
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = cO
	cP = 4681076747012145152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = cP
	py = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cO
	jj = Fn2625(m, b+1632, b+1616)
	a = m.M
	if jj != 0 {
		goto d
	}
	goto b
dY:
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = cI
	cJ = 4681073448477261824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = cJ
	ps = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cI
	jg = Fn2625(m, b+1600, b+1584)
	a = m.M
	if jg != 0 {
		goto d
	}
	goto b
dR:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bd = jq
	goto dS
dU:
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = c2
	c3 = 4681086642616795136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = c3
	pO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c2
	js = Fn2625(m, b+2704, b+2688)
	a = m.M
	if js != 0 {
		goto f
	}
	goto b
dT:
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = c0
	c1 = 4681083344081911808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = c1
	pM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c0
	jr = Fn2625(m, b+1936, b+1920)
	a = m.M
	if jr == 0 {
		goto b
	}
	goto c
dO:
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	be = ju
	goto dP
dQ:
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = c4
	c5 = 4679439574198386688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = c5
	pQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c4
	jv = Fn2625(m, b+3152, b+3136)
	a = m.M
	if jv == 0 {
		goto b
	}
	goto c
dH:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bf = jx
	goto dI
dN:
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = dg
	dh = 4681096538221445120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = dh
	p2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dg
	jD = Fn2625(m, b+3728, b+3712)
	a = m.M
	if jD != 0 {
		goto m
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = di
	dj = 4681097087977259008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = dj
	p4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = p5
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = di
	jE = Fn2625(m, b+3696, b+3680)
	a = m.M
	if jE != 0 {
		goto m
	}
	goto b
dM:
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = dc
	dd = 4681093789442375680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = dd
	pY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dc
	jB = Fn2625(m, b+3440, b+3424)
	a = m.M
	if jB != 0 {
		goto i
	}
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = de
	df = 4681095988465631232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = df
	p0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = de
	jC = Fn2625(m, b+3408, b+3392)
	a = m.M
	if jC != 0 {
		goto m
	}
	goto b
dL:
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = da
	db = 4681094888954003456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = db
	pW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = da
	jA = Fn2625(m, b+3632, b+3616)
	a = m.M
	if jA != 0 {
		goto d
	}
	goto b
dK:
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = c8
	c9 = 4681094339198189568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = c9
	pU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c8
	jz = Fn2625(m, b+3600, b+3584)
	a = m.M
	if jz != 0 {
		goto d
	}
	goto b
dJ:
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = c6
	c7 = 4680794172523806720
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = c7
	pS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c6
	jy = Fn2625(m, b+3568, b+3552)
	a = m.M
	if jy != 0 {
		goto L
	}
	goto b
dC:
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bg = jG
	goto dD
dG:
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = do
	dp = 4681102035779584000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = dp
	qa = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = do
	jJ = Fn2625(m, b+4448, b+4432)
	a = m.M
	if jJ != 0 {
		goto bF
	}
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = dq
	dr = 4681103135291211776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = dr
	qc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = dq
	jK = Fn2625(m, b+4352, b+4336)
	a = m.M
	if jK == 0 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = ak
	ds = 4681393956116758528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = ds
	dt = 4681397804407455744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = ak
	qe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = ak
	qg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = qh
	Fn845(m, b+13184, b+4320, b+4304, b+4288, b+4272)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto c
dE:
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = dm
	dn = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = dn
	p8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dm
	jI = Fn2625(m, b+3856, b+3840)
	a = m.M
	if jI != 0 {
		goto d
	}
	goto b
dF:
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = dk
	dl = 4681097637733072896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = dl
	p6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dk
	jH = Fn2625(m, b+3760, b+3744)
	a = m.M
	if jH != 0 {
		goto i
	}
	goto b
dv:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bh = jN
	goto dw
dy:
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = dC
	dD = 4681106433826095104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = dD
	qq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = dC
	jS = Fn2625(m, b+4848, b+4832)
	a = m.M
	if jS != 0 {
		goto d
	}
	goto b
dx:
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = dA
	dB = 4680799670081945600
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = dB
	qo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = dA
	jR = Fn2625(m, b+4816, b+4800)
	a = m.M
	if jR != 0 {
		goto d
	}
	goto b
dz:
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = dy
	dz = 4681105334314467328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = dz
	qm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = dy
	jQ = Fn2625(m, b+4784, b+4768)
	a = m.M
	if jQ != 0 {
		goto d
	}
	goto b
dA:
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = dw
	dx = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = dx
	qk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = dw
	jP = Fn2625(m, b+4752, b+4736)
	a = m.M
	if jP != 0 {
		goto f
	}
	goto b
dB:
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = du
	dv = 4680579767756390400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = dv
	qi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = du
	jO = Fn2625(m, b+4480, b+4464)
	a = m.M
	if jO != 0 {
		goto i
	}
	goto b
dr:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bi = jU
	goto ds
du:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = dI
	dJ = 4681109732360978432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = dJ
	qw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = dI
	jX = Fn2625(m, b+6432, b+6416)
	a = m.M
	if jX != 0 {
		goto d
	}
	goto b
dt:
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = dE
	dF = 4680580867268018176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = dF
	qs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = dE
	jV = Fn2625(m, b+4912, b+4896)
	a = m.M
	if jV != 0 {
		goto i
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = dG
	dH = 4681108632849350656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = dH
	qu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = dG
	jW = Fn2625(m, b+4880, b+4864)
	a = m.M
	if jW != 0 {
		goto d
	}
	goto b
dm:
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bj = jZ
	goto dn
dp:
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = dO
	dP = 4681113030895861760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = dP
	qC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = dO
	j2 = Fn2625(m, b+6528, b+6512)
	a = m.M
	if j2 != 0 {
		goto d
	}
	goto b
dq:
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = dM
	dN = 4681111931384233984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = dN
	qA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = dM
	j1 = Fn2625(m, b+6496, b+6480)
	a = m.M
	if j1 != 0 {
		goto f
	}
	goto b
do:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = dK
	dL = 4681110831872606208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = dL
	qy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = dK
	j0 = Fn2625(m, b+6464, b+6448)
	a = m.M
	if j0 != 0 {
		goto ap
	}
	goto b
di:
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bk = j4
	goto dj
dl:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = dS
	dT = 4681117428942372864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = dT
	qG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = dS
	j6 = Fn2625(m, b+6752, b+6736)
	a = m.M
	if j6 != 0 {
		goto d
	}
	goto b
dk:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = dQ
	dR = 4681116329430745088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = dR
	qE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = dQ
	j5 = Fn2625(m, b+6720, b+6704)
	a = m.M
	if j5 != 0 {
		goto f
	}
	goto b
dg:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bl = j8
	goto dh
de:
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bm = kc
	goto df
dc:
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bn = kf
	goto dd
c9:
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bo = ki
	goto da
db:
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = d4
	d5 = 4681130073326092288
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = d5
	qS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = d4
	kk = Fn2625(m, b+7632, b+7616)
	a = m.M
	if kk != 0 {
		goto bH
	}
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = d6
	d7 = 4681131172837720064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = d7
	qU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = d6
	kl = Fn2625(m, b+7536, b+7520)
	a = m.M
	if kl == 0 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = al
	d8 = 4681381861488852992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = d8
	d9 = 4681387908802805760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = al
	qW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = al
	qY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = qZ
	Fn845(m, b+13184, b+7504, b+7488, b+7472, b+7456)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto c
c4:
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bq = ko
	goto c5
c8:
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = ee
	ef = 4681135570884231168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = ef
	q4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = ee
	kr = Fn2625(m, b+7728, b+7712)
	a = m.M
	if kr != 0 {
		goto d
	}
	goto b
c6:
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = ec
	ed = 4681133921616789504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = ed
	q2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = ec
	kq = Fn2625(m, b+7696, b+7680)
	a = m.M
	if kq != 0 {
		goto d
	}
	goto b
c7:
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = ea
	eb = 4681132272349347840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = eb
	q0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = ea
	kp = Fn2625(m, b+7664, b+7648)
	a = m.M
	if kp == 0 {
		goto b
	}
	goto c
c0:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	br = kt
	goto c1
c2:
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = ei
	ej = 4681138869419114496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = ej
	q8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = ei
	kv = Fn2625(m, b+7792, b+7776)
	a = m.M
	if kv != 0 {
		goto d
	}
	goto b
c3:
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = eg
	eh = 4681137220151672832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = eh
	q6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = eg
	ku = Fn2625(m, b+7760, b+7744)
	a = m.M
	if ku != 0 {
		goto f
	}
	goto b
cY:
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bs = kx
	goto cZ
cW:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bt = kA
	goto cX
cU:
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bu = kD
	goto cV
cS:
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bv = kG
	goto cT
cO:
	switch bw + -1 {
	case 0, 3:
		goto d1
	default:
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kR == 0 {
		goto d2
	}
	rR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rS
	goto e
M:
	rz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rC
	Fn846(m, b+13184, b+576, b+560)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto c
cR:
	if aY == 0 {
		goto M
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ry
	kM = Fn2518(m, b+592)
	a = m.M
	if kM != 0 {
		goto c
	}
	goto M
d1:
	rD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = rE
	bz = Fn2624(m, b+752, 88272, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	if bz != 0 {
		goto d3
	}
	iN = float64(1)
d4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iN
	if bz != 0 {
		goto c
	}
	rF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = rG
	aB = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if aB < 6 {
		goto N
	}
	Cw = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(aB == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Cw) == 0) != 0 {
		goto N
	}
	if aB|128 == 195 {
		goto N
	}
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = ew
	ex = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = ex
	rH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ew
	Fn1158(m, b+11088, b+736, b+720)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
d5:
	ey = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = ey
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ey
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rM
	Fn1199(m, b+11072, b+704, b+688)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rQ
	Fn846(m, b+13184, b+672, b+656)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto c
d3:
	iN = float64(0)
	goto d4
N:
	rJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = rK
	goto d5
d2:
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eA
	*(*int64)(unsafe.Add(a, uint32(l0))) = eA
	goto e
cK:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = eJ
	goto e
ar:
	aZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if aZ == 0 {
		goto u
	}
	if aZ != 7 {
		goto d6
	}
	Cx = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(Cx) == 0 {
		goto u
	}
d6:
	bA = base.I32_wrap_i64(aZ)
	if bA != 33 {
		goto d7
	}
	sF = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = sG
	k8 = 0
	k9 = m.G0
	e = k9 - 48
	m.G0 = e
	bB = *(*int32)(unsafe.Add(a, _consts[27]))
	Cy = *(*float64)(unsafe.Add(a, uint32(b+2976)))
	aD = bB + base.I32_trunc_sat_f64_u(Cy)
	la = *(*int32)(unsafe.Add(a, uint32(aD)))
	if la == k8 {
		goto d8
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if lb != 0 {
		goto d9
	}
d8:
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = eS
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eS
v:
	eU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eU
	sH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = sH
	bC = base.I32_wrap_i64(eU)
	if bC == 33 {
		goto ea
	}
	if bC != 6 {
		goto eb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = 4665034322607079424
au:
	m.G0 = e + 48
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = sL
	ld = Fn2624(m, b+2960, 7560, 8)
	a = m.M
	a9 = base.F64_convert_i32_s(ld)
ec:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a9
	if base.F64_ne(a9, float64(0)) != 0 {
		goto u
	}
	le = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	switch le + -2 {
	case 0, 3:
		goto u
	default:
	}
	sU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = sV
	Fn847(m, b+13184, l2, b+2944)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = s1
	Fn2643(m, b+11104, b+2928, 86200, 1155536)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eX
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = s7
	Fn1720(m, b+13184, b+2912, b+2896, b+2880, b+2864)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto c
u:
	sM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = sP
	Fn2643(m, b+11104, b+2848, 93352, 1155392)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eV
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = sT
	Fn1713(m, b+13184, b+2832, b+2816, b+2800)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto c
d7:
	if bA == 6 {
		goto ed
	}
	iO = float64(0)
ee:
	a9 = iO
	goto ec
d9:
	lc = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	I = *(*int64)(unsafe.Add(a, uint32(bB+lc)))
	if I == 0 {
		eT = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = eT
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = eT
		goto v
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
		goto v
	}
	if I&4398046511104 != 0 {
		Fn2513(m, e+32, I)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto v
eb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = 4665051914793123840
	goto au
ea:
	sI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = sJ
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = 195
	Cz = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Cz))
	goto au
ed:
	iO = float64(1)
	goto ee
cy:
	if bD == 6 {
		goto ef
	}
	iP = float64(0)
eg:
	ba = iP
	goto cD
cA:
	lp = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = *(*int64)(unsafe.Add(a, uint32(bE+lp)))
	if J == 0 {
		e2 = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = e2
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = e2
		goto t
	}
	if !(18444492273895866367 < uint64(J)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = J
		goto t
	}
	if J&4398046511104 != 0 {
		Fn2513(m, f+32, J)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto t
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = 4665051914793123840
	goto aq
cB:
	td = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = td
	te = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = te
	Fn1314(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = 195
	CB = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(CB))
	goto aq
ef:
	iP = float64(1)
	goto eg
cE:
	bG = *(*int32)(unsafe.Add(a, uint32(l10)+8))
	if bG != 33 {
		goto eh
	}
	tp = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = tq
	lt = 0
	lu = m.G0
	g = lu - 48
	m.G0 = g
	bH = *(*int32)(unsafe.Add(a, _consts[27]))
	CC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	aF = bH + base.I32_trunc_sat_f64_u(CC)
	lv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if lv == lt {
		goto ei
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if lw != 0 {
		goto ej
	}
ei:
	e8 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = e8
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = e8
w:
	fa = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fa
	tr = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = tr
	bI = base.I32_wrap_i64(fa)
	if bI == 33 {
		goto ek
	}
	if bI != 6 {
		goto el
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = 4665034322607079424
av:
	m.G0 = g + 48
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = tv
	ly = Fn2624(m, b+6320, 7560, 8)
	a = m.M
	iR = base.F64_convert_i32_s(ly)
em:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iR
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = tw
	fb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fb
	CE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if base.F64_eq(CE, float64(0)) != 0 {
		goto aw
	}
	tx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = ty
	lz = Fn2624(m, b+6304, 92760, 10)
	a = m.M
	if lz == 0 {
		goto en
	}
	tz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = tA
	bJ = Fn2624(m, b+6288, 30872, 5)
	a = m.M
	if bJ != 0 {
		ff = 0
		goto eo
	}
	tB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = tE
	Fn2643(m, b+11024, b+6272, 320, 1155680)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = 0
	lC = *(*int32)(unsafe.Add(a, _consts[611]))
	lD = Fn2512(m, lB, 6)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, _consts[27]))
	bK = lD + lE
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bK))) = lC + 701
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = u
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = fc
	fd = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = fd
	fe = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = u
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = fd
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = tO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = u
	Fn869(m, b+11056, b+6256, l2, b+6240, b+6224, b+6208, b+6192, b+6176, b+6160, b+6144, b+6128)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	ff = 6
eo:
	tP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = tS
	Fn2643(m, b+13184, b+6112, 93856, 1155752)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = tU
	if bJ == 0 {
		fg = ff
		goto ep
	}
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[611]))
	lJ = Fn2512(m, lH, 6)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, _consts[27]))
	bL = lJ + lK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bL))) = lI + 701
	fg = 6
ep:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = v
	fh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = fh
	fi = 4681186148419108864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = fi
	fj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = v
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = v
	tX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = t0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = fi
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = t4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = v
	Fn869(m, b+13184, b+6096, l2, b+6080, b+6064, b+6048, b+6032, b+6016, b+6000, b+5984, b+5968)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = t8
	Fn2643(m, b+10976, b+5952, 93872, 1155824)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if fg != 6 {
		lN = 0
		lO = *(*int32)(unsafe.Add(a, _consts[611]))
		lP = Fn2512(m, lN, 6)
		a = m.M
		lQ = *(*int32)(unsafe.Add(a, _consts[27]))
		bM = lP + lQ
		*(*int32)(unsafe.Add(a, uint32(bM)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(bM))) = lO + 701
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = w
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = fk
	fl = 4681187247930736640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = fl
	fm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = w
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = w
	ub = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = ue
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = fl
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = ui
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = w
	Fn869(m, b+13184, b+5936, l2, b+5920, b+5904, b+5888, b+5872, b+5856, b+5840, b+5824, b+5808)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	uj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = um
	Fn2643(m, b+10944, b+5792, 93888, 1155896)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = x
	fn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = fn
	fo = 4681188347442364416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = fo
	fp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = x
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = uo
	up = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = up
	uq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = ur
	us = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = fo
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = x
	Fn869(m, b+11072, b+5776, l2, b+5760, b+5744, b+5728, b+5712, b+5696, b+5680, b+5664, b+5648)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
aw:
	a0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if a0 == 0 {
		goto O
	}
	if a0 != 7 {
		goto eq
	}
	CF = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(CF) == 0 {
		goto O
	}
eq:
	switch base.I32_wrap_i64(a0) + -2 {
	case 0, 3:
		goto O
	default:
	}
	vj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = vk
	Fn847(m, b+13184, l2, b+5152)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = vq
	Fn2643(m, b+11104, b+5136, 86200, 1156256)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = fB
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = vw
	Fn1720(m, b+13184, b+5120, b+5104, b+5088, b+5072)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto c
eh:
	if bG == 6 {
		goto er
	}
	iQ = float64(0)
es:
	iR = iQ
	goto em
ej:
	lx = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	K = *(*int64)(unsafe.Add(a, uint32(bH+lx)))
	if K == 0 {
		e9 = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = e9
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = e9
		goto w
	}
	if !(18444492273895866367 < uint64(K)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = K
		goto w
	}
	if K&4398046511104 != 0 {
		Fn2513(m, g+32, K)
		a = m.M
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto w
el:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = 4665051914793123840
	goto av
ek:
	ts = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = tt
	Fn1314(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = 195
	CD = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(CD))
	goto av
er:
	iQ = float64(1)
	goto es
en:
	ux = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = uy
	Fn2643(m, b+11040, b+5632, 93904, 1155968)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = 0
	lW = *(*int32)(unsafe.Add(a, _consts[611]))
	lX = Fn2512(m, lV, 6)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, _consts[27]))
	bN = lX + lY
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bN))) = lW + 701
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = y
	fq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = fq
	fr = 4681189446953992192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = fr
	fs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = y
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = uE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = fr
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = uI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = y
	Fn869(m, b+13184, b+5616, l2, b+5600, b+5584, b+5568, b+5552, b+5536, b+5520, b+5504, b+5488)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = uM
	Fn2643(m, b+10992, b+5472, 73904, 1156040)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = z
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = ft
	fu = 4679815057419272192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = fu
	fv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = z
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = fu
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = uW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = z
	Fn869(m, b+13184, b+5456, l2, b+5440, b+5424, b+5408, b+5392, b+5376, b+5360, b+5344, b+5328)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	uX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = u0
	Fn2643(m, b+10960, b+5312, 82352, 1156112)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = A
	fw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = fw
	fx = 4680395599558737920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = fx
	fy = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = A
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = u6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = fx
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = va
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = A
	Fn869(m, b+11072, b+5296, l2, b+5280, b+5264, b+5248, b+5232, b+5216, b+5200, b+5184, b+5168)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto aw
O:
	vb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = ve
	Fn2643(m, b+11104, b+5056, 93352, 1156184)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = fz
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = vi
	Fn1713(m, b+13184, b+5040, b+5024, b+5008)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto c
cx:
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	goto e
cv:
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fM
	*(*int64)(unsafe.Add(a, uint32(l0))) = fM
	goto e
ct:
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	*(*int64)(unsafe.Add(a, uint32(l0))) = fS
	goto e
al:
	fW = 4681378013198155776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = fX
	vZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = v0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = fX
	Fn1121(m, b+13184, b+7280, b+7264)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	CN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if base.F64_eq(CN, float64(0)) != 0 {
		goto D
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = v2
	Fn2643(m, b+13184, b+7248, 96648, 1181816)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = am
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fY
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l7))) = fY
	if am == 0 {
		goto c
	}
	if am != 7 {
		goto et
	}
	CO = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(CO) == 0 {
		goto c
	}
et:
	v3 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = v4
	Fn2643(m, b+13184, b+7232, 69488, 1181888)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = a2
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = v5
	if a2 == 0 {
		goto eu
	}
	if a2 != 7 {
		goto Z
	}
	CP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.I32_trunc_sat_f64_u(CP) != 0 {
		goto Z
	}
eu:
	fZ = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	if fZ == 0 {
		goto ax
	}
	if fZ != 7 {
		goto ev
	}
	CQ = *(*float64)(unsafe.Add(a, uint32(l10)))
	if base.I32_trunc_sat_f64_u(CQ) == 0 {
		goto ax
	}
ev:
	v6 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = v7
	Fn2643(m, b+11104, b+7056, 96648, 1181960)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = v9
ew:
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = wd
	mC = m.G0
	D = mC - 32
	m.G0 = D
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836])))
	if f1 != 1 {
		goto ex
	}
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	CR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	CS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	X = base.B2i32(we == 1) & base.F64_eq(CR, CS)
P:
	m.G0 = D + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	if X != 0 {
		goto ey
	}
	iT = float64(1)
ez:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iT
	if X != 0 {
		goto c
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if mE == 0 {
		goto bt
	}
	wj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = wm
	Fn1562(m, b+11088, b+7008, 92344, b+6992, 1182032, 1)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto c
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	bV = base.B2i32(uint32(aG&-5) < 3) | base.B2i32(aG&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(bV)
	if bV != 0 {
		goto D
	}
	goto al
cn:
	mx = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	L = *(*int64)(unsafe.Add(a, uint32(bS+mx)))
	if L == 0 {
		fU = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = fU
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = fU
		goto s
	}
	if !(18444492273895866367 < uint64(L)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = L
		goto s
	}
	if L&4398046511104 != 0 {
		Fn2513(m, h+32, L)
		a = m.M
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto s
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = 4665051914793123840
	goto ak
co:
	vV = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = vW
	Fn1314(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 195
	CM = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(CM))
	goto ak
cq:
	iS = float64(0)
	goto cr
ax:
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f0
	goto ew
ex:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
	bX = base.I32_wrap_i64(f1)
	if bX&-129 != 67 {
		goto eA
	}
	if bW&-129 == 67 {
		wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836])))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = wf
		wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = wg
		wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
		*(*int64)(unsafe.Add(a, uint32(D))) = wh
		wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839])))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = wi
		mD = Fn2625(m, D+16, D)
		a = m.M
		X = mD
		goto P
	}
eA:
	if bX != bW {
		X = 0
		goto P
	}
	CT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[837])))
	CU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[838])))
	X = base.B2i32(base.I32_trunc_sat_f64_u(CT) == base.I32_trunc_sat_f64_u(CU))
	goto P
ey:
	iT = float64(0)
	goto ez
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if bY != 33 {
		goto eB
	}
	wu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = wv
	mI = 0
	mJ = m.G0
	i = mJ - 48
	m.G0 = i
	bZ = *(*int32)(unsafe.Add(a, _consts[27]))
	CV = *(*float64)(unsafe.Add(a, uint32(b+1008)))
	aI = bZ + base.I32_trunc_sat_f64_u(CV)
	mK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if mK == mI {
		goto eC
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if mL != 0 {
		goto eD
	}
eC:
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = f4
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = f4
x:
	f6 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = f6
	ww = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ww
	b0 = base.I32_wrap_i64(f6)
	if b0 == 33 {
		goto eE
	}
	if b0 != 6 {
		goto eF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = 4665034322607079424
ay:
	m.G0 = i + 48
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = wA
	mN = Fn2624(m, b+992, 7560, 8)
	a = m.M
	b1 = base.B2i32(mN == 0)
eG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(b1)
	f7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f7
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wB
	goto J
ch:
	if a3 == 0 {
		goto J
	}
	ws = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = wt
	mH = Fn2518(m, b+1024)
	a = m.M
	if mH == 0 {
		goto J
	}
	goto ai
eB:
	b1 = base.B2i32(bY != 6)
	goto eG
eD:
	mM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	N = *(*int64)(unsafe.Add(a, uint32(bZ+mM)))
	if N == 0 {
		f5 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = f5
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = f5
		goto x
	}
	if !(18444492273895866367 < uint64(N)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = N
		goto x
	}
	if N&4398046511104 != 0 {
		Fn2513(m, i+32, N)
		a = m.M
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto x
eF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = 4665051914793123840
	goto ay
eE:
	wx = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = wy
	Fn1314(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = 195
	CW = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(CW))
	goto ay
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	mP = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if mP != 5 {
		goto eH
	}
	iY = float64(0)
eI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iY
	goto K
ci:
	if a4 == 0 {
		goto K
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = wE
	mO = Fn2518(m, b+976)
	a = m.M
	if mO == 0 {
		goto K
	}
	goto aj
eH:
	iY = float64(1)
	goto eI
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if b2 != 33 {
		goto eJ
	}
	wQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = wR
	mU = 0
	mV = m.G0
	j = mV - 48
	m.G0 = j
	b3 = *(*int32)(unsafe.Add(a, _consts[27]))
	CX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[847])))
	aJ = b3 + base.I32_trunc_sat_f64_u(CX)
	mW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if mW == mU {
		goto eK
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if mX != 0 {
		goto eL
	}
eK:
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ga
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ga
y:
	gc = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gc
	wS = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = wS
	b4 = base.I32_wrap_i64(gc)
	if b4 == 33 {
		goto eM
	}
	if b4 != 6 {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = 4665034322607079424
az:
	m.G0 = j + 48
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = wW
	mZ = Fn2624(m, b+4656, 7560, 8)
	a = m.M
	b5 = base.B2i32(mZ == 0)
eO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(b5)
	gd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gd
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wX
	goto H
ce:
	if a5 == 0 {
		goto H
	}
	wO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = wP
	mT = Fn2518(m, b+4688)
	a = m.M
	if mT == 0 {
		goto H
	}
	goto ag
eJ:
	b5 = base.B2i32(b2 != 6)
	goto eO
eL:
	mY = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	O = *(*int64)(unsafe.Add(a, uint32(b3+mY)))
	if O == 0 {
		gb = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = gb
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = gb
		goto y
	}
	if !(18444492273895866367 < uint64(O)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = O
		goto y
	}
	if O&4398046511104 != 0 {
		Fn2513(m, j+32, O)
		a = m.M
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto y
eN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = 4665051914793123840
	goto az
eM:
	wT = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = wU
	Fn1314(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = 195
	CY = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(CY))
	goto az
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	m1 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if m1 != 5 {
		goto eP
	}
	i3 = float64(0)
eQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i3
	goto I
cf:
	if a6 == 0 {
		goto I
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = w0
	m0 = Fn2518(m, b+4640)
	a = m.M
	if m0 == 0 {
		goto I
	}
	goto ah
eP:
	i3 = float64(1)
	goto eQ
q:
	xe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = xh
	Fn2643(m, b+11104, b+2288, 93352, 1182248)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	gj = 4681379112709783552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = gj
	gk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gl
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = xj
	Fn1713(m, b+13184, b+2272, b+2256, b+2240)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto c
b7:
	if b6 == 6 {
		goto eR
	}
	i4 = float64(0)
eS:
	bb = i4
	goto cc
b9:
	m9 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	P = *(*int64)(unsafe.Add(a, uint32(b7+m9)))
	if P == 0 {
		gh = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = gh
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = gh
		goto r
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = P
		goto r
	}
	if P&4398046511104 != 0 {
		Fn2513(m, k+32, P)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto r
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = 4665051914793123840
	goto af
ca:
	xa = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = xb
	Fn1314(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = 195
	C1 = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C1))
	goto af
eR:
	i4 = float64(1)
	goto eS
o:
	xQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = xT
	Fn2643(m, b+11088, b+2528, 93352, 1182464)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gA
	xU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = xX
	Fn1713(m, b+13184, b+2512, b+2496, b+2480)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xZ
	goto c
bY:
	aM = base.B2i32(b9 != 6)
	gx = ao
	goto b3
b0:
	nm = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(ca+nm)))
	if Q == 0 {
		gv = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = gv
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = gv
		goto p
	}
	if !(18444492273895866367 < uint64(Q)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = Q
		goto p
	}
	if Q&4398046511104 != 0 {
		Fn2513(m, l+32, Q)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto p
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = 4665051914793123840
	goto ae
b1:
	xz = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = xA
	Fn1314(m, l+32, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 195
	C4 = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C4))
	goto ae
bU:
	gN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = gN
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gN
	yl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ym
	Z = b + 1392
	W = b + 1376
	ny = m.G0
	F = ny - 32
	m.G0 = F
	gP = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if gP != 1 {
		goto eT
	}
	yn = *(*int64)(unsafe.Add(a, uint32(W)+8))
	C9 = *(*float64)(unsafe.Add(a, uint32(Z)))
	Da = *(*float64)(unsafe.Add(a, uint32(W)))
	ae = base.B2i32(yn == 1) & base.F64_eq(C9, Da)
Q:
	m.G0 = F + 32
	if ae != 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if ap == 0 {
		goto j
	}
	if ap != 7 {
		goto eU
	}
	Dd = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(Dd) == 0 {
		goto j
	}
eU:
	cg = base.I32_wrap_i64(ap)
	if cg != 33 {
		goto eV
	}
	ys = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = yt
	nA = 0
	nB = m.G0
	n = nB - 48
	m.G0 = n
	ch = *(*int32)(unsafe.Add(a, _consts[27]))
	De = *(*float64)(unsafe.Add(a, uint32(b+1360)))
	aN = ch + base.I32_trunc_sat_f64_u(De)
	nC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if nC == nA {
		goto eW
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if nD != 0 {
		goto eX
	}
eW:
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = gQ
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = gQ
z:
	gS = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gS
	yu = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = yu
	ci = base.I32_wrap_i64(gS)
	if ci == 33 {
		goto eY
	}
	if ci != 6 {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = 4665034322607079424
aA:
	m.G0 = n + 48
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = yy
	nF = Fn2624(m, b+1344, 7560, 8)
	a = m.M
	yz = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	aO = base.B2i32(nF == 0)
	gT = yz
e0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(aO)
	if aO == 0 {
		goto j
	}
	if gT&4294967295 == 5 {
		goto j
	}
	yA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = yD
	Fn2643(m, b+11072, b+1328, 86200, 1182752)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = yL
	Fn1720(m, b+11104, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
e1:
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = yX
	goto c
bT:
	cc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cd = base.I32_wrap_i64(gI)
	if cd&-129 != 67 {
		goto e2
	}
	if cc&-129 == 67 {
		x7 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = x7
		x8 = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = x8
		x9 = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(E))) = x9
		ya = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = ya
		nv = Fn2625(m, E+16, E)
		a = m.M
		ad = nv
		goto G
	}
e2:
	if cd != cc {
		ad = 0
		goto G
	}
	C7 = *(*float64)(unsafe.Add(a, uint32(Y)))
	C8 = *(*float64)(unsafe.Add(a, uint32(V)))
	ad = base.B2i32(base.I32_trunc_sat_f64_u(C7) == base.I32_trunc_sat_f64_u(C8))
	goto G
j:
	yM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = yP
	Fn2643(m, b+11072, b+1248, 93352, 1182824)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = yV
	Fn1713(m, b+11104, b+1232, b+1216, b+1200)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto e1
eT:
	ce = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cf = base.I32_wrap_i64(gP)
	if cf&-129 != 67 {
		goto e3
	}
	if ce&-129 == 67 {
		yo = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = yo
		yp = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = yp
		yq = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(F))) = yq
		yr = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = yr
		nz = Fn2625(m, F+16, F)
		a = m.M
		ae = nz
		goto Q
	}
e3:
	if cf != ce {
		ae = 0
		goto Q
	}
	Db = *(*float64)(unsafe.Add(a, uint32(Z)))
	Dc = *(*float64)(unsafe.Add(a, uint32(W)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(Db) == base.I32_trunc_sat_f64_u(Dc))
	goto Q
eV:
	aO = base.B2i32(cg != 6)
	gT = ap
	goto e0
eX:
	nE = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	R = *(*int64)(unsafe.Add(a, uint32(ch+nE)))
	if R == 0 {
		gR = 0
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = gR
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = gR
		goto z
	}
	if !(18444492273895866367 < uint64(R)) {
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = R
		goto z
	}
	if R&4398046511104 != 0 {
		Fn2513(m, n+32, R)
		a = m.M
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto z
eZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = 4665051914793123840
	goto aA
eY:
	yv = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = yw
	Fn1314(m, n+32, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = 195
	Df = *(*float64)(unsafe.Add(a, uint32(n)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Df))
	goto aA
bL:
	aQ = base.B2i32(cj != 6)
	gZ = aq
	goto bQ
bN:
	nP = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	S = *(*int64)(unsafe.Add(a, uint32(ck+nP)))
	if S == 0 {
		gX = 0
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = gX
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = gX
		goto n
	}
	if !(18444492273895866367 < uint64(S)) {
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = S
		goto n
	}
	if S&4398046511104 != 0 {
		Fn2513(m, o+32, S)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto n
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = 4665051914793123840
	goto ab
bO:
	y3 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = y4
	Fn1314(m, o+32, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = 195
	Di = *(*float64)(unsafe.Add(a, uint32(o)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Di))
	goto ab
ac:
	zf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = zi
	Fn2643(m, b+11088, b+3296, 86200, 1182896)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = g2
	zj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = zo
	Fn1720(m, b+13184, b+3280, b+3264, b+3248, b+3232)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = zq
	goto c
bR:
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ze
	nS = Fn2637(m, b+3328, b+3312)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if 0 < nS {
		goto g
	}
	goto ac
bu:
	ob = Fn2534(m, co, cm)
	a = m.M
	aa = ob
	goto bv
F:
	au = ht<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aa
bw:
	if base.F64_ge(B, float64(0)) == 0 {
		goto e4
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto F
	}
e4:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto aB
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto aB
	}
	cr = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
e5:
	au = base.I64_extend_i32_u(cr) | -2212217395085312
	goto aa
bx:
	hw = 9221120237041090560
	goto by
aB:
	oc = 0
	cp = Fn2512(m, oc, 4)
	a = m.M
	od = *(*int32)(unsafe.Add(a, _consts[27]))
	aS = cp + od
	hx = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(B, float64(0))
	if uint64(hx) < 4294967296 {
		goto e6
	}
	cq = 2
e7:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cq
	cr = cp
	goto e5
e6:
	cq = 1
	goto e7
bz:
	hy = -2243003720663040
	goto bA
bk:
	oq = Fn2534(m, cv, ct)
	a = m.M
	ab = oq
	goto bl
E:
	av = hG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto Y
bm:
	if base.F64_ge(C, float64(0)) == 0 {
		goto e8
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto E
	}
e8:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto aC
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto aC
	}
	cy = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
e9:
	av = base.I64_extend_i32_u(cy) | -2212217395085312
	goto Y
bn:
	hJ = 9221120237041090560
	goto bo
aC:
	or = 0
	cw = Fn2512(m, or, 4)
	a = m.M
	os = *(*int32)(unsafe.Add(a, _consts[27]))
	aU = cw + os
	hK = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = hK
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(C, float64(0))
	if uint64(hK) < 4294967296 {
		goto fa
	}
	cx = 2
fb:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cx
	cy = cw
	goto e9
fa:
	cx = 1
	goto fb
bp:
	hL = -2243003720663040
	goto bq
bh:
	AH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = AK
	Fn2643(m, b+11088, b+4032, 86200, 1183112)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = h0
	AL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = AQ
	Fn1720(m, b+13184, b+4016, b+4000, b+3984, b+3968)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AS
	goto c
bb:
	if cA == 6 {
		goto fc
	}
	i5 = float64(0)
fd:
	bc = i5
	hW = aw
	goto bg
bd:
	oE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	T = *(*int64)(unsafe.Add(a, uint32(cB+oE)))
	if T == 0 {
		hU = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = hU
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = hU
		goto l
	}
	if !(18444492273895866367 < uint64(T)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = T
		goto l
	}
	if T&4398046511104 != 0 {
		Fn2513(m, p+32, T)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto l
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 4665051914793123840
	goto X
be:
	Aq = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = Ar
	Fn1314(m, p+32, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 195
	Dn = *(*float64)(unsafe.Add(a, uint32(p)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Dn))
	goto X
fc:
	i5 = float64(1)
	goto fd
a8:
	h5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h5
	*(*int64)(unsafe.Add(a, uint32(l0))) = h5
	goto e
a7:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = az
	ih = 4681381861488852992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = ih
	ii = 4681390657581875200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = az
	Bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Be
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = az
	Bf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = Bg
	Fn845(m, b+13184, b+2096, b+2080, b+2064, b+2048)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto c
a6:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = ay
	ie = 4681381861488852992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = ie
	ig = 4681389558070247424
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = ay
	A9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Ba
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ay
	Bb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Bc
	Fn845(m, b+13184, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	goto c
U:
	im = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	cD = base.I32_wrap_i64(im)
	if cD != 33 {
		goto fe
	}
	Bl = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Bm
	oW = 0
	oX = m.G0
	q = oX - 48
	m.G0 = q
	cE = *(*int32)(unsafe.Add(a, _consts[27]))
	Dp = *(*float64)(unsafe.Add(a, uint32(b+496)))
	aW = cE + base.I32_trunc_sat_f64_u(Dp)
	oY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if oY == oW {
		goto ff
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if oZ != 0 {
		goto fg
	}
ff:
	in = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = in
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = in
A:
	ip = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ip
	Bn = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Bn
	cF = base.I32_wrap_i64(ip)
	if cF == 33 {
		goto fh
	}
	if cF != 6 {
		goto fi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = 4665034322607079424
aD:
	m.G0 = q + 48
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Br
	o1 = Fn2624(m, b+480, 7560, 8)
	a = m.M
	Bs = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	aX = base.B2i32(o1 == 0)
	iq = Bs
fj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(aX)
	if aX == 0 {
		goto h
	}
	if iq == 5 {
		goto h
	}
	Bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Bu
	Bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Bw
	Fn2643(m, b+11088, b+464, 86200, 1182536)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = is
	it = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = it
	iu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = is
	Bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	BA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = BA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Bz
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = it
	Fn1720(m, b+13184, b+448, b+432, b+416, b+400)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = BC
	goto c
a3:
	if il == 0 {
		goto h
	}
	Bj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Bk
	oV = Fn2518(m, b+512)
	a = m.M
	if oV == 0 {
		goto h
	}
	goto U
fe:
	aX = base.B2i32(cD != 6)
	iq = im & 4294967295
	goto fj
fg:
	o0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	U = *(*int64)(unsafe.Add(a, uint32(cE+o0)))
	if U == 0 {
		io = 0
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = io
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = io
		goto A
	}
	if !(18444492273895866367 < uint64(U)) {
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = U
		goto A
	}
	if U&4398046511104 != 0 {
		Fn2513(m, q+32, U)
		a = m.M
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto A
fi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = 4665051914793123840
	goto aD
fh:
	Bo = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Bp
	Fn1314(m, q+32, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = 195
	Dq = *(*float64)(unsafe.Add(a, uint32(q)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Dq))
	goto aD
aY:
	BD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = BE
	Fn1721(m, b+13184, b+320)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = BG
	goto aZ
aE:
	pm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pm == 0 {
		goto fk
	}
	Ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ci
	goto e
S:
	iw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = iw
	ix = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = ix
	BM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = BN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iw
	Fn1714(m, b+8096, b+272, b+256)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = BP
	pb = Fn2624(m, b+240, 96968, 1)
	a = m.M
	if pb != 0 {
		goto fl
	}
	iy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = iy
	iz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = iz
	BQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = BR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iy
	Fn1714(m, b+8064, b+224, b+208)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = BT
	pd = Fn2624(m, b+192, 96976, 1)
	a = m.M
	if pd == 0 {
		goto B
	}
fl:
	iA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = iA
	iB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = iB
	BU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = BV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iA
	Fn1714(m, b+8032, b+176, b+160)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = BX
	pf = Fn2624(m, b+144, 96984, 1)
	a = m.M
	if pf != 0 {
		goto aE
	}
	iC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = iC
	iD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = iD
	BY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = BZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iC
	Fn1714(m, b+8000, b+128, b+112)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B1
	ph = Fn2624(m, b+96, 96992, 1)
	a = m.M
	if ph != 0 {
		goto aE
	}
	goto B
a0:
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = BL
	o8 = Fn2637(m, b+304, b+288)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	if o8 != -1 {
		goto B
	}
	goto S
C:
	B7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = B8
	goto T
a1:
	if iF == 0 {
		goto C
	}
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B6
	pk = Fn2518(m, b+48)
	a = m.M
	if pk != 0 {
		goto T
	}
	goto C
fk:
	iG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iG
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	goto e
a2:
	iJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = iJ
	goto e
}
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, F, h, i, j, G, k, H, l, n, o, I, J int32
	var K, L, N, O, P, p, Q int32
	var q, r, R, S, T, U, s, V, W, X, Y, Z, t, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, u, c, ak, al, am, an, v int64
	var e, w, f, x, ao, ap, aq, d, y, g, z, A, B float64
	C = m.G0
	b = C - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(D-(b+288)) < 131073 {
		goto d
	}
	Fn935(m, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if r == 1 {
		h = l4
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	Fn1032(m, b+256, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = b + 256
e:
	e = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn2643(m, b+272, b+176, 88008, 1254248)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 1
	k = base.B2i32(r == s) & base.F64_eq(ao, base.F64_convert_i32_u(j&335544064))
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if V != s {
		goto h
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = ap
i:
	if k != 0 {
		goto j
	}
	l = 10256
k:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
m:
	if l&o == 0 {
		goto n
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn2643(m, b+256, b+144, 87840, 1254320)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l3))) = A
	if base.I32_wrap_i64(t) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto b
	}
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn894(m, b+256, l1, b+128, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	Fn2643(m, b+256, b+64, 87808, 1254392)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+256))
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l3))) = B
	if base.I32_wrap_i64(u) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto c
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2336
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		i = 0
		goto o
	}
	w = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), w)), e)
	if base.F64_lt(f, float64(0)) != 0 {
		goto p
	}
	x = f
q:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	j = i
	goto g
p:
	x = base.F64_add(f, w)
	goto q
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn1032(m, b+256, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = aq
	goto i
j:
	l = 10262
	goto k
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto r
	}
	y = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto s
	}
	z = g
t:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
r:
	o = n
	goto m
s:
	z = base.F64_add(g, y)
	goto t
n:
	if k == 0 {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[611]))
	O = Fn2512(m, L, 6)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[27]))
	p = O + P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 588
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn884(m, b+208, b+48, l1, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, gF, b, co, c, e, f, h, i, g, k, j, d, ai, aj, cp int32
	var gG, gH, gI, cq, gJ, cr, by, cs, l, ct, gK, n, gL, gM, gN, gO int32
	var gP, gQ, cu, gR, gS, gT, cv, gU, cw, gV, aP, gW, gX, gY, gZ, be int32
	var g0, aQ, ak, g1, w, cx, cy, g2, bf, aR, al, g3, x, cz, cA, g4 int32
	var bg, aS, am, g5, y, cB, cC, g6, bh, aT, an, g7, z, cD, cE, g8 int32
	var bi, aU, ao, g9, A, cF, cG, ha, bj, aV, ap, hb, B, cH, cI, hc int32
	var bk, aW, aq, hd, C, cJ, cK, he, bl, aX, ar, hf, D, cL, cM, hg int32
	var bm, hh, aY, as, hi, E, cN, cO, hj, aZ, hk, hl, hm, hn, ho, cP int32
	var hp, hq, hr, hs, ht, hu, bz, cQ, cR, cS, hv, hw, hx, cT, hy, hz int32
	var hA, a0, at, hB, F, cU, cV, hC, bn, cW, hD, hE, hF, hG, hH, bA int32
	var bB, hI, hJ, cX, hK, hL, hM, hN, hO, a1, au, hP, G, cY, cZ, hQ int32
	var a2, hR, hS, hT, hU, hV, hW, hX, hY, bC, c0, q, c1, hZ, a3, av int32
	var h0, H, c2, c3, h1, a4, h2, h3, h4, h5, h6, a5, aw, h7, I, c4 int32
	var c5, h8, a6, h9, ia, ib, ic, c6, id, ie, bD, c7, ax, ig, ih, ii int32
	var c8, c9, ij, ik, da, bE, bF, a7, db, il, im, dc, in, dd, io, de int32
	var df, u, s, v, dg, ip, iq, ir, dh, is, it, p, di, bG, iu, iv int32
	var iw, dj, ix, iy, a8, ay, iz, J, dk, dl, iA, bo, iB, iC, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, a9, az, iP, K, dm, dn int32
	var iQ, bp, iR, ba, aA, iS, L, do, dp, iT, bq, iU, iV, bb, aB, iW int32
	var N, dq, dr, iX, br, iY, iZ, i0, i1, i2, ds, i3, i4, i5, dt, bH int32
	var du, aC, i6, i7, i8, i9, ja, dv, jb, jc, bc, aD, jd, O, dw, dx int32
	var je, bs, jf, jg, bd, aE, jh, P, dy, dz, ji, bt, jj, jk, jl, jm int32
	var jn, dA, jo, jp, jq, dB, bI, dC, r, jr, js, jt, ju, jv, dD, bJ int32
	var dE, Q, jw, jx, jy, dF, bK, dG, bu, jz, jA, jB, jC, dH, jD, aF int32
	var aG, aH, aI, jE, bL, dI, dJ, dK, jF, jG, jH, bM, dL, bN, dM, jI int32
	var jJ, jK, jL, jM, dN, dO, bO, dP, dQ, jN, bP, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ int32
	var o, dR, j0, j1, j2, j3, j4, dS, j5, j6, bQ, j7, j8, j9, ka, kb int64
	var kc, kd, bR, ke, kf, kg, dT, R, kh, ki, kj, kk, kl, km, kn, ko int64
	var kp, Z, kq, kr, aa, bS, dU, ks, kt, dV, ku, kv, kw, kx, ky, bT int64
	var dW, kz, kA, dX, kB, kC, kD, kE, kF, bU, dY, kG, kH, dZ, kI, kJ int64
	var kK, kL, kM, bV, d0, kN, kO, d1, kP, kQ, kR, kS, kT, bW, d2, kU int64
	var kV, d3, kW, kX, kY, kZ, k0, bX, d4, k1, k2, d5, k3, k4, k5, k6 int64
	var k7, bY, d6, k8, k9, d7, la, lb, lc, ld, le, bZ, d8, lf, lg, d9 int64
	var lh, li, lj, lk, ll, lm, ln, ea, eb, ec, ed, ee, lo, lp, lq, lr int64
	var ls, lt, lu, lv, lw, S, ef, eg, lx, ly, lz, lA, lB, lC, eh, ei int64
	var T, ej, ek, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l6, l7, l8, l9, ma, mb int64
	var mc, md, b0, me, mf, mg, mh, mi, el, em, mj, mk, en, eo, b1, ep int64
	var eq, ml, mm, mn, mo, mp, mq, mr, ms, mt, er, es, mu, mv, mw, mx int64
	var my, mz, et, eu, ev, ew, mA, mB, mC, mD, ex, mE, ey, ez, mF, mG int64
	var mH, mI, mJ, mK, eA, eB, eC, eD, eE, eF, eG, mL, mM, mN, mO, mP int64
	var mQ, mR, mS, mT, mU, mV, b2, mW, mX, mY, mZ, m0, eH, m1, eI, eJ int64
	var m2, m3, m4, m5, m6, m7, m8, m9, eK, eL, eM, eN, eO, na, nb, nc int64
	var nd, ne, nf, ng, eP, eQ, nh, ni, b3, b4, nj, nk, eR, eS, eT, eU int64
	var nl, nm, eV, nn, no, np, nq, nr, ns, nt, eW, nu, nv, nw, nx, ny int64
	var nz, eX, nA, nB, nC, nD, nE, nF, eY, nG, nH, nI, nJ, nK, nL, nM int64
	var nN, nO, nP, nQ, nR, nS, nT, eZ, e0, nU, nV, b5, b6, e1, e2, nW int64
	var nX, b7, e3, nY, nZ, e4, ab, e5, e6, n0, n1, n2, n3, n4, n5, n6 int64
	var n7, n8, n9, oa, e7, e8, e9, fa, fb, ob, oc, od, oe, of, fc, og int64
	var oh, oi, b8, b9, bv, fd, fe, oj, ok, ol, om, on, oo, op, oq, or int64
	var os, ot, ou, ff, fg, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF int64
	var oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int64
	var oW, oX, oY, fh, fi, oZ, o0, fj, fk, o1, o2, fl, fm, fn, fo, fp int64
	var o3, o4, o5, o6, o7, fq, o8, o9, fr, fs, pa, pb, ft, pc, pd, pe int64
	var pf, pg, ca, ph, pi, pj, pk, pl, fu, fv, pm, pn, fw, po, pp, pq int64
	var pr, ps, cb, pt, pu, pv, U, pw, px, py, pz, pA, pB, fx, pC, pD int64
	var pE, pF, pG, pH, pI, pJ, pK, pL, pM, V, pN, pO, pP, pQ, pR, pS int64
	var fy, pT, pU, fz, fA, pV, pW, fB, pX, pY, pZ, p0, p1, cc, p2, p3 int64
	var p4, p5, p6, fC, fD, p7, p8, fE, p9, qa, qb, qc, qd, cd, qe, qf int64
	var qg, W, qh, qi, qj, qk, ql, qm, fF, qn, qo, qp, qq, qr, qs, qt int64
	var qu, qv, qw, qx, fG, fH, qy, qz, qA, qB, qC, fI, qD, qE, qF, qG int64
	var qH, qI, qJ, qK, qL, qM, qN, qO, X, qP, qQ, qR, qS, qT, qU, qV int64
	var qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb int64
	var rc, rd, re, rf, rg, rh, ri, rj, rk, fJ, fK, rl, rm, rn, ro, rp int64
	var rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, fL int64
	var aJ, fM, ce, fN, rE, Y, rF, bw, fO, rG, fP, fQ, rH, fR, fS, rI float64
	var rJ, ac, aK, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW float64
	var rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc float64
	var sd, se, sf, fT, sg, sh, si, sj, fU, sk, ad, fV, cf, fW, fX, sl float64
	var fY, fZ, sm, sn, so, sp, sq, sr, ss, st, f0, f1, f2, su, ae, f3 float64
	var cg, f4, sv, sw, sx, sy, f5, sz, sA, sB, sC, f6, sD, sE, sF, af float64
	var f7, ch, f8, sG, sH, f9, ga, sI, sJ, sK, sL, sM, gb, sN, sO, sP float64
	var sQ, gc, gd, sR, sS, sT, sU, ge, gf, gg, sV, sW, sX, sY, gh, gi float64
	var aL, gj, ci, gk, gl, gm, sZ, s0, s1, s2, gn, gp, gq, s3, s4, s5 float64
	var s6, gr, gs, gt, aM, gu, cj, gv, aN, gw, ck, gx, aO, gy, cl, gz float64
	var bx, gA, s7, ag, gB, cm, gC, s8, ah, gD, cn, gE float64
	_, _, _, _, _, _ = g0, ii, ik, il, iD, iF
	t = 0
	gF = m.G0
	b = gF - 7696
	m.G0 = b
	co = -1
	c = t
	e = t
	f = t
	h = t
	i = t
	g = t
	k = t
	j = t
	d = t
	ai = t
	aj = t
	cp = t
aa:
	if co == 1 {
		u = k
		s = ai
		v = aj
		dg = cp
		goto J
	}
	if 33030144 <= uint32(b+5600) {
		goto K
	}
	gG = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(gG-(b+5600)) < 131073 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = aj
	Fn935(m, b+5600)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
K:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = o
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gI = base.B2i32(dR == 1)
	if dR == 1 {
		cr = l4
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = aj
	cq = b + 5184
	j0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = j1
	Fn1032(m, cq, b+3496)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cr = cq
ab:
	aJ = *(*float64)(unsafe.Add(a, uint32(cr)))
	if base.F64_lt(base.F64_abs(aJ), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	cs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
	l = aj
ad:
	rE = *(*float64)(unsafe.Add(a, uint32(l4)))
	ct = gI & base.F64_eq(rE, base.F64_convert_i32_u(cs&335544064))
	Y = base.F64_convert_i32_u(ct)
	if ct != 1 {
		bw = Y
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = j3
	Fn2643(m, b+5168, b+3480, 87824, 1250432)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = j4
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = dS
	rF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	bw = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(dS) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(rF) == 0))
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = bw
	n = b + 5592
	fO = float64(0)
	if base.F64_gt(bw, fO)|base.F64_lt(bw, fO) != 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = j6
	Fn2643(m, b+5568, b+3464, 4488, 1250504)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 2
	gM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	rG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = base.F64_convert_i32_u(base.B2i32(gM != 7) | base.B2i32(base.I32_trunc_sat_f64_u(rG) != 0))
af:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = bQ
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = j7
	if 1 < uint64(bQ+-1) {
		goto ag
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto L
	}
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = bR
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = ke
	if 1 < uint64(bR+-1) {
		goto ah
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) == 1 {
		goto M
	}
	aP = 0
h:
	gW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gW != 9 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kl
	Fn1130(m, b+5104, b+3304)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727])))
	rI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[726])))
	ac = rI
	Z = km
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kr
	Fn2643(m, b+5072, b+3288, 87784, 1254176)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = aa
	aK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = aK
	if aa != 1 {
		goto ak
	}
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(aK, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(aK, float64(15)) != 0 {
		goto c
	}
	if base.F64_ne(aK, float64(1)) != 0 {
		goto i
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	rv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rC
	Fn893(m, b+4880, l1, b+456, b+440, b+424, b+408)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
b:
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
	*(*int64)(unsafe.Add(a, uint32(l0))) = fL
	m.G0 = b + 7696
	return
a:
	jM = int32(m.ExcTag)
	rD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jM == 0 {
		goto am
	}
	m.ExcPending = 1
an:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	rn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ru
	Fn893(m, b+3520, l1, b+520, b+504, b+488, b+472)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = rg
	Fn893(m, b+3776, l1, b+984, b+968, b+952, b+936)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if Z == 1 {
		ah = ac
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ri
	Fn1032(m, b+3760, b+920)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	ah = s8
aq:
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	dL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
	bN = e
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 1
	dM = dL & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = base.F64_convert_i32_u(dM)
	if dM == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	rj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = rk
	Fn2643(m, b+3744, b+904, 87824, 1260584)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fK
	rl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = rm
	Fn892(m, b+3728, l1, b+888, b+872)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	oX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = oY
	Fn2643(m, b+4208, b+2040, 87856, 1257056)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	oZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = o0
	Fn2643(m, b+4192, b+2024, 87824, 1257128)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	o1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = o2
	Fn2643(m, b+4176, b+2008, 87936, 1257200)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = fm
	fn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = fn
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fl
	a9 = b + 1992
	az = b + 1976
	iP = m.G0
	K = iP - 32
	m.G0 = K
	fp = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if fp != 1 {
		goto au
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	sN = *(*float64)(unsafe.Add(a, uint32(a9)))
	sO = *(*float64)(unsafe.Add(a, uint32(az)))
	bp = base.B2i32(o3 == 1) & base.F64_eq(sN, sO)
j:
	m.G0 = K + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = Y
	if bp != 0 {
		goto av
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	if 1 < uint64(fq+-1) {
		goto aw
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	gd = float64(0)
	if base.F64_gt(gc, gd)|base.F64_lt(gc, gd) == 1 {
		goto N
	}
k:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = ca
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = ph
	if 1 < uint64(ca+-1) {
		goto ax
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	gg = float64(0)
	if base.F64_gt(gf, gg)|base.F64_lt(gf, gg) == 1 {
		goto O
	}
l:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = cb
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = pt
	if 1 < uint64(cb+-1) {
		goto ay
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	gi = float64(0)
	if base.F64_gt(gh, gi)|base.F64_lt(gh, gi) == 1 {
		goto P
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pB
	Fn2643(m, b+4080, b+1240, 90656, 1257344)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = fx
	pC = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = pC
	if fx != 1 {
		goto az
	}
	dt = b + 5456
aA:
	aL = *(*float64)(unsafe.Add(a, uint32(dt)))
	if base.F64_lt(base.F64_abs(aL), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	du = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
	aC = g
aC:
	if du&2 == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pM
	Fn893(m, b+5440, l1, b+1208, b+1192, b+1176, b+1160)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	aF = f
	aG = h
	aH = i
	aI = aC
n:
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = q2
	if Z == 1 {
		ag = ac
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q4
	Fn1032(m, b+3808, b+1064)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	ag = s7
aE:
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	dI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
	dJ = c
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 1
	dK = dI & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = base.F64_convert_i32_u(dK)
	if dK == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = q8
	Fn891(m, b+3792, l1, b+1048, b+1032)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	oP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = oW
	Fn893(m, b+4224, l1, b+2168, b+2152, b+2136, b+2120)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = oO
	Fn893(m, b+4240, l1, b+2264, b+2248, b+2232, b+2216)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto b
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	oz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = oG
	Fn893(m, b+4256, l1, b+2360, b+2344, b+2328, b+2312)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto b
J:
	if dg != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	nU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nV
	Fn2643(m, b+4448, b+232, 87976, 1256624)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	Fn2643(m, b+4432, b+216, 71056, 1256696)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nX
	Fn2643(m, b+4416, b+200, 99792, 1256768)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = b7
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = b7
	dh = base.I32_wrap_i64(b7)
	if dh != 33 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nZ
	is = 0
	it = m.G0
	p = it - 48
	m.G0 = p
	di = *(*int32)(unsafe.Add(a, _consts[27]))
	sG = *(*float64)(unsafe.Add(a, uint32(b+184)))
	bG = di + base.I32_trunc_sat_f64_u(sG)
	iu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if iu == is {
		goto aM
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if iv != 0 {
		goto aN
	}
aM:
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = e4
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = e4
f:
	e6 = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = e6
	n0 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = n0
	dj = base.I32_wrap_i64(e6)
	if dj == 33 {
		goto aO
	}
	if dj != 6 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 4665034322607079424
Q:
	m.G0 = p + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n4
	ix = Fn2624(m, b+168, 7560, 8)
	a = m.M
	ga = base.F64_convert_i32_s(ix)
aQ:
	*(*int64)(unsafe.Add(a, uint32(s))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = ga
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = n6
	sI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	if base.F64_eq(sI, float64(0)) != 0 {
		goto aR
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = n8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	n9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oa
	Fn2643(m, b+4384, b+152, 87824, 1256840)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = e8
	e9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = e9
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e7
	a8 = b + 136
	ay = b + 120
	iz = m.G0
	J = iz - 32
	m.G0 = J
	fb = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if fb != 1 {
		goto aS
	}
	ob = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	sJ = *(*float64)(unsafe.Add(a, uint32(a8)))
	sK = *(*float64)(unsafe.Add(a, uint32(ay)))
	bo = base.B2i32(ob == 1) & base.F64_eq(sJ, sK)
o:
	m.G0 = J + 32
	if bo != 0 {
		goto aT
	}
	gb = float64(98528)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = gb
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = fc
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = og
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oi
	Fn2643(m, b+4352, b+104, 99824, 1256912)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = b8
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = bv
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = fd
	fe = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ok
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	Fn2471(m, b+4304, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
aR:
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[896]))
	*(*int32)(unsafe.Add(a, _consts[896])) = iE + -1
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = aj
	if 9218868437227405311 < base.I64_reinterpret_f64(aJ)&9223372036854775807 {
		by = 0
		goto aV
	}
	fM = float64(4.294967296e+09)
	ce = base.F64_copysign(base.F64_sub(aJ, base.F64_mul(base.F64_trunc(base.F64_mul(aJ, float64(2.3283064365386963e-10))), fM)), aJ)
	if base.F64_lt(ce, float64(0)) != 0 {
		goto aW
	}
	fN = ce
aX:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fN))
aV:
	cs = by
	l = by
	goto ad
aW:
	fN = base.F64_add(ce, fM)
	goto aX
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = kb
	Fn2643(m, b+5552, b+3432, 4488, 1250576)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = kd
	Fn2643(m, b+5536, b+3416, 87824, 1250648)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = 2
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	rH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = base.F64_convert_i32_u(base.B2i32(gQ != 7) | base.B2i32(base.I32_trunc_sat_f64_u(rH) != 0))
	goto g
ag:
	if bQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = j9
	gN = Fn2518(m, b+3448)
	a = m.M
	if gN == 0 {
		goto g
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[611]))
	cv = Fn2512(m, gS, 6)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, _consts[27]))
	cw = cv + gU
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(cw))) = gT + 587
	dT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = dT
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = base.F64_convert_i32_u(cv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dT
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = R
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = kj
	Fn883(m, b+5120, b+3384, l1, b+3368, b+3352, b+3336)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	aP = 1
	goto h
ah:
	cu = 0
	if bR == 0 {
		aP = cu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = kg
	gR = Fn2518(m, b+3400)
	a = m.M
	if gR == 0 {
		aP = cu
		goto h
	}
	goto M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ko
	Fn2643(m, b+5088, b+3320, 32800, 1254104)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729])))
	rJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[728])))
	ac = rJ
	Z = kp
	goto aj
aY:
	if Z == 1 {
		af = ac
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nJ
	Fn1032(m, b+4496, b+2456)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	sF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	af = sF
aZ:
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	c7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
	ax = k
a1:
	if c7&2048 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nR
	Fn893(m, b+4480, l1, b+2440, b+2424, b+2408, b+2392)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = nT
	Fn2643(m, b+4464, b+2376, 87856, 1256552)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[896]))
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, _consts[896])) = c9
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = eZ
	ij = *(*int32)(unsafe.Add(a, _consts[897]))
	if c8 < ij {
		dd = c9
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	ik = 0
	da = *(*int32)(unsafe.Add(a, _consts[896]))
	bE = *(*int32)(unsafe.Add(a, _consts[897]))
	if da <= bE {
		db = bE
		goto a2
	}
	bF = bE
a3:
	if bF != 0 {
		goto a4
	}
	a7 = 8
a5:
	if a7 < da {
		bF = a7
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[897])) = a7
	db = a7
a2:
	il = 0
	im = *(*int32)(unsafe.Add(a, _consts[898]))
	dc = Fn931(m, im, db*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[898])) = dc
	if dc != 0 {
		goto a6
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = mc
	Fn893(m, b+4864, l1, b+3240, b+3224, b+3208, b+3192)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = Y
	fX = float64(0)
	if base.F64_gt(Y, fX)|base.F64_lt(Y, fX) != 1 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = base.F64_convert_i32_u(l1)
	hx = *(*int32)(unsafe.Add(a, _consts[27]))
	cT = hx + l1
	md = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[453]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = md
	sl = *(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[456])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = sl
a8:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = b0
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = me
	if 1 < uint64(b0+-1) {
		goto a9
	}
	fY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	fZ = float64(0)
	if base.F64_gt(fY, fZ)|base.F64_lt(fY, fZ) == 1 {
		goto S
	}
d:
	if Z == 1 {
		ae = ac
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = m7
	Fn1032(m, b+4656, b+2744)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	su = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[851])))
	ae = su
ba:
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
	q = j
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 1
	c1 = c0 & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = base.F64_convert_i32_u(c1)
	if c1 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	m8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = m9
	Fn2643(m, b+4640, b+2728, 87824, 1255976)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = eL
	eM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = eM
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eK
	a3 = b + 2712
	av = b + 2696
	h0 = m.G0
	H = h0 - 32
	m.G0 = H
	eO = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if eO != 1 {
		goto bd
	}
	na = *(*int64)(unsafe.Add(a, uint32(av)+8))
	sv = *(*float64)(unsafe.Add(a, uint32(a3)))
	sw = *(*float64)(unsafe.Add(a, uint32(av)))
	a4 = base.B2i32(na == 1) & base.F64_eq(sv, sw)
p:
	m.G0 = H + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = 2
	if a4 != 0 {
		goto be
	}
	f5 = float64(1)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = f5
	if a4 != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ng
	Fn2643(m, b+4608, b+2680, 87824, 1256048)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eQ
	Fn2643(m, b+5472, b+2664, 87936, 1256120)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ni
	Fn2643(m, b+4592, b+2648, 69344, 1256192)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = b3
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = nk
	Fn2643(m, b+4576, b+2632, 87936, 1256264)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eS
	Fn2643(m, b+4560, b+2616, 69344, 1256336)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eU
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = nm
	a5 = b + 2600
	aw = b + 2584
	h7 = m.G0
	I = h7 - 32
	m.G0 = I
	eV = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if eV != 1 {
		goto bh
	}
	nn = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	sz = *(*float64)(unsafe.Add(a, uint32(a5)))
	sA = *(*float64)(unsafe.Add(a, uint32(aw)))
	a6 = base.B2i32(nn == 1) & base.F64_eq(sz, sA)
q:
	m.G0 = I + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = 2
	if a6 != 0 {
		goto bi
	}
	f6 = float64(1)
bj:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = f6
	if a6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = nt
	Fn2643(m, b+4544, b+2568, 99432, 1256408)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = eW
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = nu
	if base.I32_wrap_i64(eW) != 1 {
		goto bk
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = nw
bl:
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = nz
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = 1
	sD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = base.F64_add(sD, float64(1))
	if base.I32_wrap_i64(eX) != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	Fn2532(m, 42, 67560)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lU
	Fn893(m, b+4928, l1, b+392, b+376, b+360, b+344)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if Z == 1 {
		ad = ac
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lW
	Fn1032(m, b+4912, b+328)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	sk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	ad = sk
bn:
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto bo
	}
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
	cR = d
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 1
	cS = cQ & 2048
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = base.F64_convert_i32_u(cS)
	if cS == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lY
	Fn850(m, b+4896, l1, float64(9), b+312)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto b
i:
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = bS
	dU = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bS
	aQ = b + 3272
	ak = b + 3256
	g1 = m.G0
	w = g1 - 32
	m.G0 = w
	dV = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if dV != bS {
		goto bq
	}
	ku = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	rK = *(*float64)(unsafe.Add(a, uint32(aQ)))
	rL = *(*float64)(unsafe.Add(a, uint32(ak)))
	bf = base.B2i32(ku == 1) & base.F64_eq(rK, rL)
r:
	m.G0 = w + 32
	if bf != 0 {
		goto a7
	}
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = bT
	dW = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bT
	aR = b + 2488
	al = b + 2472
	g3 = m.G0
	x = g3 - 32
	m.G0 = x
	dX = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if dX != bT {
		goto br
	}
	kB = *(*int64)(unsafe.Add(a, uint32(al)+8))
	rO = *(*float64)(unsafe.Add(a, uint32(aR)))
	rP = *(*float64)(unsafe.Add(a, uint32(al)))
	bg = base.B2i32(kB == 1) & base.F64_eq(rO, rP)
s:
	m.G0 = x + 32
	if bg != 0 {
		goto aY
	}
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = bU
	dY = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bU
	aS = b + 2296
	am = b + 2280
	g5 = m.G0
	y = g5 - 32
	m.G0 = y
	dZ = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if dZ != bU {
		goto bs
	}
	kI = *(*int64)(unsafe.Add(a, uint32(am)+8))
	rS = *(*float64)(unsafe.Add(a, uint32(aS)))
	rT = *(*float64)(unsafe.Add(a, uint32(am)))
	bh = base.B2i32(kI == 1) & base.F64_eq(rS, rT)
t:
	m.G0 = y + 32
	if bh != 0 {
		goto aI
	}
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = bV
	d0 = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bV
	aT = b + 2200
	an = b + 2184
	g7 = m.G0
	z = g7 - 32
	m.G0 = z
	d1 = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if d1 != bV {
		goto bt
	}
	kP = *(*int64)(unsafe.Add(a, uint32(an)+8))
	rW = *(*float64)(unsafe.Add(a, uint32(aT)))
	rX = *(*float64)(unsafe.Add(a, uint32(an)))
	bi = base.B2i32(kP == 1) & base.F64_eq(rW, rX)
u:
	m.G0 = z + 32
	if bi != 0 {
		goto aH
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = bW
	d2 = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bW
	aU = b + 2104
	ao = b + 2088
	g9 = m.G0
	A = g9 - 32
	m.G0 = A
	d3 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if d3 != bW {
		goto bu
	}
	kW = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	r0 = *(*float64)(unsafe.Add(a, uint32(aU)))
	r1 = *(*float64)(unsafe.Add(a, uint32(ao)))
	bj = base.B2i32(kW == 1) & base.F64_eq(r0, r1)
v:
	m.G0 = A + 32
	if bj != 0 {
		goto b
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = bX
	d4 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bX
	aV = b + 2072
	ap = b + 2056
	hb = m.G0
	B = hb - 32
	m.G0 = B
	d5 = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if d5 != bX {
		goto bv
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	r4 = *(*float64)(unsafe.Add(a, uint32(aV)))
	r5 = *(*float64)(unsafe.Add(a, uint32(ap)))
	bk = base.B2i32(k3 == 1) & base.F64_eq(r4, r5)
w:
	m.G0 = B + 32
	if bk != 0 {
		goto at
	}
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = bY
	d6 = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bY
	aW = b + 1016
	aq = b + 1000
	hd = m.G0
	C = hd - 32
	m.G0 = C
	d7 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if d7 != bY {
		goto bw
	}
	la = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	r8 = *(*float64)(unsafe.Add(a, uint32(aW)))
	r9 = *(*float64)(unsafe.Add(a, uint32(aq)))
	bl = base.B2i32(la == 1) & base.F64_eq(r8, r9)
x:
	m.G0 = C + 32
	if bl != 0 {
		goto ap
	}
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = bZ
	d8 = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bZ
	aX = b + 856
	ar = b + 840
	hf = m.G0
	D = hf - 32
	m.G0 = D
	d9 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if d9 != bZ {
		goto bx
	}
	lh = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	sc = *(*float64)(unsafe.Add(a, uint32(aX)))
	sd = *(*float64)(unsafe.Add(a, uint32(ar)))
	bm = base.B2i32(lh == 1) & base.F64_eq(sc, sd)
y:
	m.G0 = D + 32
	if bm == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = Y
	fT = float64(0)
	if base.F64_gt(Y, fT)|base.F64_lt(Y, fT) != 1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ln
	Fn2643(m, b+3712, b+824, 87824, 1260656)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = eb
	ec = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ec
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ea
	aY = b + 808
	as = b + 792
	hi = m.G0
	E = hi - 32
	m.G0 = E
	ee = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if ee != 1 {
		goto by
	}
	lo = *(*int64)(unsafe.Add(a, uint32(as)+8))
	sg = *(*float64)(unsafe.Add(a, uint32(aY)))
	sh = *(*float64)(unsafe.Add(a, uint32(as)))
	aZ = base.B2i32(lo == 1) & base.F64_eq(sg, sh)
z:
	m.G0 = E + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = 2
	if aZ != 0 {
		goto bz
	}
	fU = float64(1)
bA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = fU
	if aZ != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lu
	Fn2643(m, b+3680, b+776, 87840, 1260728)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[611]))
	hn = Fn2512(m, hl, 6)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, _consts[27]))
	cP = hn + ho
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hm + 580
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = S
	ef = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ef
	eg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eg
	Fn876(m, b+3616, b+760, l1, b+744, b+728, b+712, b+696)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lC
	Fn2643(m, b+3600, b+680, 87840, 1260800)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = ei
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = T
	ej = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ej
	ek = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ek
	Fn876(m, b+5552, b+664, l1, b+648, b+632, b+616, b+600)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lM
	Fn893(m, b+3536, l1, b+584, b+568, b+552, b+536)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto b
ak:
	be = base.I32_trunc_sat_f64_u(aK)
	g0 = base.B2i32(base.I32_wrap_i64(aa) != 1)
	if base.I32_wrap_i64(aa) != 1 {
		goto bB
	}
	if be == 0 {
		goto c
	}
bB:
	if base.I32_wrap_i64(aa) != 1 {
		goto bC
	}
	if be == 11 {
		goto c
	}
bC:
	if base.I32_wrap_i64(aa) != 1 {
		goto bD
	}
	if be == 15 {
		goto c
	}
bD:
	if base.I32_wrap_i64(aa) != 1 {
		goto i
	}
	if be == 1 {
		goto al
	}
	goto i
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cy = base.I32_wrap_i64(dV)
	if cy&-129 != 67 {
		goto bE
	}
	if cx&-129 == 67 {
		kv = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = kv
		kw = *(*int64)(unsafe.Add(a, uint32(aQ)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = kw
		kx = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(w))) = kx
		ky = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = ky
		g2 = Fn2625(m, w+16, w)
		a = m.M
		bf = g2
		goto r
	}
bE:
	if cy != cx {
		bf = 0
		goto r
	}
	rM = *(*float64)(unsafe.Add(a, uint32(aQ)))
	rN = *(*float64)(unsafe.Add(a, uint32(ak)))
	bf = base.B2i32(base.I32_trunc_sat_f64_u(rM) == base.I32_trunc_sat_f64_u(rN))
	goto r
br:
	cz = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cA = base.I32_wrap_i64(dX)
	if cA&-129 != 67 {
		goto bF
	}
	if cz&-129 == 67 {
		kC = *(*int64)(unsafe.Add(a, uint32(aR)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = kC
		kD = *(*int64)(unsafe.Add(a, uint32(aR)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = kD
		kE = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(x))) = kE
		kF = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = kF
		g4 = Fn2625(m, x+16, x)
		a = m.M
		bg = g4
		goto s
	}
bF:
	if cA != cz {
		bg = 0
		goto s
	}
	rQ = *(*float64)(unsafe.Add(a, uint32(aR)))
	rR = *(*float64)(unsafe.Add(a, uint32(al)))
	bg = base.B2i32(base.I32_trunc_sat_f64_u(rQ) == base.I32_trunc_sat_f64_u(rR))
	goto s
bs:
	cB = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cC = base.I32_wrap_i64(dZ)
	if cC&-129 != 67 {
		goto bG
	}
	if cB&-129 == 67 {
		kJ = *(*int64)(unsafe.Add(a, uint32(aS)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = kJ
		kK = *(*int64)(unsafe.Add(a, uint32(aS)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = kK
		kL = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(y))) = kL
		kM = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = kM
		g6 = Fn2625(m, y+16, y)
		a = m.M
		bh = g6
		goto t
	}
bG:
	if cC != cB {
		bh = 0
		goto t
	}
	rU = *(*float64)(unsafe.Add(a, uint32(aS)))
	rV = *(*float64)(unsafe.Add(a, uint32(am)))
	bh = base.B2i32(base.I32_trunc_sat_f64_u(rU) == base.I32_trunc_sat_f64_u(rV))
	goto t
bt:
	cD = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cE = base.I32_wrap_i64(d1)
	if cE&-129 != 67 {
		goto bH
	}
	if cD&-129 == 67 {
		kQ = *(*int64)(unsafe.Add(a, uint32(aT)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = kQ
		kR = *(*int64)(unsafe.Add(a, uint32(aT)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = kR
		kS = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(z))) = kS
		kT = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = kT
		g8 = Fn2625(m, z+16, z)
		a = m.M
		bi = g8
		goto u
	}
bH:
	if cE != cD {
		bi = 0
		goto u
	}
	rY = *(*float64)(unsafe.Add(a, uint32(aT)))
	rZ = *(*float64)(unsafe.Add(a, uint32(an)))
	bi = base.B2i32(base.I32_trunc_sat_f64_u(rY) == base.I32_trunc_sat_f64_u(rZ))
	goto u
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cG = base.I32_wrap_i64(d3)
	if cG&-129 != 67 {
		goto bI
	}
	if cF&-129 == 67 {
		kX = *(*int64)(unsafe.Add(a, uint32(aU)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = kX
		kY = *(*int64)(unsafe.Add(a, uint32(aU)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = kY
		kZ = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(A))) = kZ
		k0 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = k0
		ha = Fn2625(m, A+16, A)
		a = m.M
		bj = ha
		goto v
	}
bI:
	if cG != cF {
		bj = 0
		goto v
	}
	r2 = *(*float64)(unsafe.Add(a, uint32(aU)))
	r3 = *(*float64)(unsafe.Add(a, uint32(ao)))
	bj = base.B2i32(base.I32_trunc_sat_f64_u(r2) == base.I32_trunc_sat_f64_u(r3))
	goto v
bv:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cI = base.I32_wrap_i64(d5)
	if cI&-129 != 67 {
		goto bJ
	}
	if cH&-129 == 67 {
		k4 = *(*int64)(unsafe.Add(a, uint32(aV)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = k4
		k5 = *(*int64)(unsafe.Add(a, uint32(aV)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = k5
		k6 = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(B))) = k6
		k7 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = k7
		hc = Fn2625(m, B+16, B)
		a = m.M
		bk = hc
		goto w
	}
bJ:
	if cI != cH {
		bk = 0
		goto w
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(aV)))
	r7 = *(*float64)(unsafe.Add(a, uint32(ap)))
	bk = base.B2i32(base.I32_trunc_sat_f64_u(r6) == base.I32_trunc_sat_f64_u(r7))
	goto w
bw:
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cK = base.I32_wrap_i64(d7)
	if cK&-129 != 67 {
		goto bK
	}
	if cJ&-129 == 67 {
		lb = *(*int64)(unsafe.Add(a, uint32(aW)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = lb
		lc = *(*int64)(unsafe.Add(a, uint32(aW)))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = lc
		ld = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(C))) = ld
		le = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = le
		he = Fn2625(m, C+16, C)
		a = m.M
		bl = he
		goto x
	}
bK:
	if cK != cJ {
		bl = 0
		goto x
	}
	sa = *(*float64)(unsafe.Add(a, uint32(aW)))
	sb = *(*float64)(unsafe.Add(a, uint32(aq)))
	bl = base.B2i32(base.I32_trunc_sat_f64_u(sa) == base.I32_trunc_sat_f64_u(sb))
	goto x
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cM = base.I32_wrap_i64(d9)
	if cM&-129 != 67 {
		goto bL
	}
	if cL&-129 == 67 {
		li = *(*int64)(unsafe.Add(a, uint32(aX)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = li
		lj = *(*int64)(unsafe.Add(a, uint32(aX)))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = lj
		lk = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(D))) = lk
		ll = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = ll
		hg = Fn2625(m, D+16, D)
		a = m.M
		bm = hg
		goto y
	}
bL:
	if cM != cL {
		bm = 0
		goto y
	}
	se = *(*float64)(unsafe.Add(a, uint32(aX)))
	sf = *(*float64)(unsafe.Add(a, uint32(ar)))
	bm = base.B2i32(base.I32_trunc_sat_f64_u(se) == base.I32_trunc_sat_f64_u(sf))
	goto y
by:
	cN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cO = base.I32_wrap_i64(ee)
	if cO&-129 != 67 {
		goto bM
	}
	if cN&-129 == 67 {
		lp = *(*int64)(unsafe.Add(a, uint32(aY)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = lp
		lq = *(*int64)(unsafe.Add(a, uint32(aY)))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = lq
		lr = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(E))) = lr
		ls = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = ls
		hj = Fn2625(m, E+16, E)
		a = m.M
		aZ = hj
		goto z
	}
bM:
	if cO != cN {
		aZ = 0
		goto z
	}
	si = *(*float64)(unsafe.Add(a, uint32(aY)))
	sj = *(*float64)(unsafe.Add(a, uint32(as)))
	aZ = base.B2i32(base.I32_trunc_sat_f64_u(si) == base.I32_trunc_sat_f64_u(sj))
	goto z
bz:
	fU = float64(0)
	goto bA
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		bz = 0
		goto bN
	}
	fV = float64(4.294967296e+09)
	cf = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), fV)), ad)
	if base.F64_lt(cf, float64(0)) != 0 {
		goto bO
	}
	fW = cf
bP:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fW))
bN:
	cQ = bz
	cR = bz
	goto bp
bO:
	fW = base.F64_add(cf, fV)
	goto bP
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = mi
	Fn2643(m, b+4848, b+3160, 72688, 1254824)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = em
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = el
	*(*int64)(unsafe.Add(a, uint32(l2))) = em
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = mk
	Fn2643(m, b+4832, b+3144, 72672, 1254896)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = eo
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = b1
	ep = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = en
	a0 = b + 3128
	at = b + 3112
	hB = m.G0
	F = hB - 32
	m.G0 = F
	eq = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if eq != b1 {
		goto bQ
	}
	ml = *(*int64)(unsafe.Add(a, uint32(at)+8))
	sm = *(*float64)(unsafe.Add(a, uint32(a0)))
	sn = *(*float64)(unsafe.Add(a, uint32(at)))
	bn = base.B2i32(ml == 1) & base.F64_eq(sm, sn)
A:
	m.G0 = F + 32
	if bn == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	cW = b + 5456
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mr
	Fn2643(m, cW, b+3096, 88272, 1254968)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	bB = cW
bS:
	et = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = eu
	Fn2643(m, b+4784, b+3016, 72952, 1255256)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ew
	Fn2643(m, b+5440, b+3000, 99576, 1255328)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = mB
	cX = Fn2624(m, b+2984, 99784, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = base.F64_convert_i32_s(cX)
	if cX == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mD
	Fn2643(m, b+4768, b+2968, 72952, 1255400)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = ex
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = mE
	if base.I32_wrap_i64(ex) != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	Fn2532(m, 42, 67560)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto e
a9:
	if b0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = mg
	hy = Fn2518(m, b+3176)
	a = m.M
	if hy == 0 {
		goto d
	}
	goto S
bQ:
	cU = *(*int32)(unsafe.Add(a, uint32(at)+8))
	cV = base.I32_wrap_i64(eq)
	if cV&-129 != 67 {
		goto bU
	}
	if cU&-129 == 67 {
		mm = *(*int64)(unsafe.Add(a, uint32(a0)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = mm
		mn = *(*int64)(unsafe.Add(a, uint32(a0)))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = mn
		mo = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(F))) = mo
		mp = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = mp
		hC = Fn2625(m, F+16, F)
		a = m.M
		bn = hC
		goto A
	}
bU:
	if cV != cU {
		bn = 0
		goto A
	}
	so = *(*float64)(unsafe.Add(a, uint32(a0)))
	sp = *(*float64)(unsafe.Add(a, uint32(at)))
	bn = base.B2i32(base.I32_trunc_sat_f64_u(so) == base.I32_trunc_sat_f64_u(sp))
	goto A
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mt
	Fn2643(m, b+4800, b+3080, 94288, 1255040)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = es
	hF = Fn2624(m, b+3064, 97000, 4)
	a = m.M
	if hF != 0 {
		goto bV
	}
	bA = b + 5552
bW:
	my = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = mz
	bB = b + 5440
	goto bS
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = mv
	Fn2643(m, b+5424, b+3048, 94816, 1255112)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = mx
	Fn2643(m, b+5408, b+3032, 88272, 1255184)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	bA = b + 5408
	goto bW
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mK
	Fn2643(m, b+4736, b+2920, 94816, 1255544)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eB
	Fn2643(m, b+4720, b+2904, 97168, 1255616)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = eD
	eE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = eE
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eC
	a1 = b + 2888
	au = b + 2872
	hP = m.G0
	G = hP - 32
	m.G0 = G
	eG = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	if eG != 1 {
		goto bX
	}
	mL = *(*int64)(unsafe.Add(a, uint32(au)+8))
	sq = *(*float64)(unsafe.Add(a, uint32(a1)))
	sr = *(*float64)(unsafe.Add(a, uint32(au)))
	a2 = base.B2i32(mL == 1) & base.F64_eq(sq, sr)
B:
	m.G0 = G + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = 2
	if a2 != 0 {
		goto bY
	}
	f0 = float64(1)
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = f0
	if a2 != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = mR
	Fn2643(m, b+5360, b+2856, 72952, 1255688)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = mT
	Fn2643(m, b+5344, b+2840, 99576, 1255760)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mV
	hT = Fn2624(m, b+2824, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = base.F64_convert_i32_s(hT)
b0:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = b2
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = mW
	if 1 < uint64(b2+-1) {
		goto b1
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[781])))
	f2 = float64(0)
	if base.F64_gt(f1, f2)|base.F64_lt(f1, f2) == 1 {
		goto V
	}
	goto d
bT:
	ey = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = ey
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = mG
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ey
	Fn1562(m, b+5392, b+2952, 99576, b+2936, 1255472, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = mI
	goto U
bX:
	cY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cZ = base.I32_wrap_i64(eG)
	if cZ&-129 != 67 {
		goto b2
	}
	if cY&-129 == 67 {
		mM = *(*int64)(unsafe.Add(a, uint32(a1)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = mM
		mN = *(*int64)(unsafe.Add(a, uint32(a1)))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = mN
		mO = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(G))) = mO
		mP = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = mP
		hQ = Fn2625(m, G+16, G)
		a = m.M
		a2 = hQ
		goto B
	}
b2:
	if cZ != cY {
		a2 = 0
		goto B
	}
	ss = *(*float64)(unsafe.Add(a, uint32(a1)))
	st = *(*float64)(unsafe.Add(a, uint32(au)))
	a2 = base.B2i32(base.I32_trunc_sat_f64_u(ss) == base.I32_trunc_sat_f64_u(st))
	goto B
bY:
	f0 = float64(0)
	goto bZ
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = m0
	Fn2643(m, b+4688, b+2792, 72952, 1255832)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = eH
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = m1
	if base.I32_wrap_i64(eH) != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	Fn2532(m, 42, 67560)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto e
b1:
	if b2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = mY
	hU = Fn2518(m, b+2808)
	a = m.M
	if hU == 0 {
		goto d
	}
	goto V
b3:
	eI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = eI
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eI
	Fn1562(m, b+5328, b+2776, 99576, b+2760, 1255904, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = m5
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		bC = 0
		goto b4
	}
	f3 = float64(4.294967296e+09)
	cg = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), f3)), ae)
	if base.F64_lt(cg, float64(0)) != 0 {
		goto b5
	}
	f4 = cg
b6:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f4))
b4:
	c0 = bC
	q = bC
	goto bc
b5:
	f4 = base.F64_add(cg, f3)
	goto b6
bd:
	c2 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	c3 = base.I32_wrap_i64(eO)
	if c3&-129 != 67 {
		goto b7
	}
	if c2&-129 == 67 {
		nb = *(*int64)(unsafe.Add(a, uint32(a3)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = nb
		nc = *(*int64)(unsafe.Add(a, uint32(a3)))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = nc
		nd = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(H))) = nd
		ne = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = ne
		h1 = Fn2625(m, H+16, H)
		a = m.M
		a4 = h1
		goto p
	}
b7:
	if c3 != c2 {
		a4 = 0
		goto p
	}
	sx = *(*float64)(unsafe.Add(a, uint32(a3)))
	sy = *(*float64)(unsafe.Add(a, uint32(av)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(sx) == base.I32_trunc_sat_f64_u(sy))
	goto p
be:
	f5 = float64(0)
	goto bf
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	c5 = base.I32_wrap_i64(eV)
	if c5&-129 != 67 {
		goto b8
	}
	if c4&-129 == 67 {
		no = *(*int64)(unsafe.Add(a, uint32(a5)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = no
		np = *(*int64)(unsafe.Add(a, uint32(a5)))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = np
		nq = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(I))) = nq
		nr = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = nr
		h8 = Fn2625(m, I+16, I)
		a = m.M
		a6 = h8
		goto q
	}
b8:
	if c5 != c4 {
		a6 = 0
		goto q
	}
	sB = *(*float64)(unsafe.Add(a, uint32(a5)))
	sC = *(*float64)(unsafe.Add(a, uint32(aw)))
	a6 = base.B2i32(base.I32_trunc_sat_f64_u(sB) == base.I32_trunc_sat_f64_u(sC))
	goto q
bi:
	f6 = float64(0)
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ny
	Fn1020(m, b+4528, b+2552)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = nD
	Fn1562(m, b+4512, b+2536, 99432, b+2520, 1256480, 1)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = nF
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	if eY == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = 2
	sE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	c6 = base.B2i32(eY != 7) | base.B2i32(base.I32_trunc_sat_f64_u(sE) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = base.F64_convert_i32_u(c6)
	if c6 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = nH
	Fn873(m, b+5424, l1, b+2504)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		bD = 0
		goto b9
	}
	f7 = float64(4.294967296e+09)
	ch = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), f7)), af)
	if base.F64_lt(ch, float64(0)) != 0 {
		goto ca
	}
	f8 = ch
cb:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f8))
b9:
	c7 = bD
	ax = bD
	goto a1
ca:
	f8 = base.F64_add(ch, f7)
	goto cb
R:
	io = *(*int32)(unsafe.Add(a, _consts[898]))
	de = io + dd*164 + -164
	df = b + 3516
	if df == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	u = ax
	s = n
	v = l
	dg = 0
	goto J
a6:
	in = *(*int32)(unsafe.Add(a, _consts[896]))
	dd = in
	goto R
a4:
	a7 = bF << 1
	goto a5
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[896]))
	*(*int32)(unsafe.Add(a, _consts[896])) = iG + -1
	op = *(*int64)(unsafe.Add(a, _consts[899]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = op
	oq = *(*int64)(unsafe.Add(a, _consts[900]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = os
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	ot = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ou
	Fn2643(m, b+4288, b+296, 4488, 1256984)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = v
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ff
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oy
	Fn731(m, b+4272, l1, b+280, b+264, b+248)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto b
aL:
	if dh == 6 {
		goto cd
	}
	f9 = float64(0)
ce:
	ga = f9
	goto aQ
aN:
	iw = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ab = *(*int64)(unsafe.Add(a, uint32(di+iw)))
	if ab == 0 {
		e5 = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = e5
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = e5
		goto f
	}
	if !(18444492273895866367 < uint64(ab)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = ab
		goto f
	}
	if ab&4398046511104 != 0 {
		Fn2513(m, p+32, ab)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto f
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = 4665051914793123840
	goto Q
aO:
	n1 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = n2
	Fn1314(m, p+32, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 195
	sH = *(*float64)(unsafe.Add(a, uint32(p)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(sH))
	goto Q
cd:
	f9 = float64(1)
	goto ce
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dl = base.I32_wrap_i64(fb)
	if dl&-129 != 67 {
		goto cf
	}
	if dk&-129 == 67 {
		oc = *(*int64)(unsafe.Add(a, uint32(a8)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = oc
		od = *(*int64)(unsafe.Add(a, uint32(a8)))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = od
		oe = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(J))) = oe
		of = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = of
		iA = Fn2625(m, J+16, J)
		a = m.M
		bo = iA
		goto o
	}
cf:
	if dl != dk {
		bo = 0
		goto o
	}
	sL = *(*float64)(unsafe.Add(a, uint32(a8)))
	sM = *(*float64)(unsafe.Add(a, uint32(ay)))
	bo = base.B2i32(base.I32_trunc_sat_f64_u(sL) == base.I32_trunc_sat_f64_u(sM))
	goto o
aT:
	gb = float64(99808)
	goto aU
au:
	dm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dn = base.I32_wrap_i64(fp)
	if dn&-129 != 67 {
		goto cg
	}
	if dm&-129 == 67 {
		o4 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = o4
		o5 = *(*int64)(unsafe.Add(a, uint32(a9)))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = o5
		o6 = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(K))) = o6
		o7 = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = o7
		iQ = Fn2625(m, K+16, K)
		a = m.M
		bp = iQ
		goto j
	}
cg:
	if dn != dm {
		bp = 0
		goto j
	}
	sP = *(*float64)(unsafe.Add(a, uint32(a9)))
	sQ = *(*float64)(unsafe.Add(a, uint32(az)))
	bp = base.B2i32(base.I32_trunc_sat_f64_u(sP) == base.I32_trunc_sat_f64_u(sQ))
	goto j
av:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	if 1 < uint64(fy+-1) {
		goto ch
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) == 1 {
		goto W
	}
C:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = cc
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = p2
	if 1 < uint64(cc+-1) {
		goto ci
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	gq = float64(0)
	if base.F64_gt(gp, gq)|base.F64_lt(gp, gq) == 1 {
		goto X
	}
D:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = cd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = qe
	if 1 < uint64(cd+-1) {
		goto cj
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	gt = float64(0)
	if base.F64_gt(gs, gt)|base.F64_lt(gs, gt) == 1 {
		goto Y
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = qm
	Fn2643(m, b+3952, b+1768, 90656, 1259576)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = fF
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = qn
	if fF != 1 {
		goto ck
	}
	dB = b + 5456
cl:
	aM = *(*float64)(unsafe.Add(a, uint32(dB)))
	if base.F64_lt(base.F64_abs(aM), float64(9.223372036854776e+18)) == 0 {
		goto cm
	}
	dC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
	r = i
cn:
	if dC&2 == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	qq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = qx
	Fn893(m, b+5440, l1, b+1736, b+1720, b+1704, b+1688)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	aF = f
	aG = h
	aH = r
	aI = g
	goto n
N:
	fr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = fr
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fs
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pb
	ba = b + 1416
	aA = b + 1400
	iS = m.G0
	L = iS - 32
	m.G0 = L
	ft = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if ft != 1 {
		goto cp
	}
	pc = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	sR = *(*float64)(unsafe.Add(a, uint32(ba)))
	sS = *(*float64)(unsafe.Add(a, uint32(aA)))
	bq = base.B2i32(pc == 1) & base.F64_eq(sR, sS)
F:
	m.G0 = L + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = 2
	if bq != 0 {
		goto cq
	}
	ge = float64(1)
cr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = ge
	goto k
aw:
	if fq == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = o9
	iR = Fn2518(m, b+1432)
	a = m.M
	if iR == 0 {
		goto k
	}
	goto N
cp:
	do = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dp = base.I32_wrap_i64(ft)
	if dp&-129 != 67 {
		goto cs
	}
	if do&-129 == 67 {
		pd = *(*int64)(unsafe.Add(a, uint32(ba)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = pd
		pe = *(*int64)(unsafe.Add(a, uint32(ba)))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = pe
		pf = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(L))) = pf
		pg = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = pg
		iT = Fn2625(m, L+16, L)
		a = m.M
		bq = iT
		goto F
	}
cs:
	if dp != do {
		bq = 0
		goto F
	}
	sT = *(*float64)(unsafe.Add(a, uint32(ba)))
	sU = *(*float64)(unsafe.Add(a, uint32(aA)))
	bq = base.B2i32(base.I32_trunc_sat_f64_u(sT) == base.I32_trunc_sat_f64_u(sU))
	goto F
cq:
	ge = float64(0)
	goto cr
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pl
	Fn2643(m, b+5472, b+1368, 87936, 1257272)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	fu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = fu
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fv
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = pn
	bb = b + 1352
	aB = b + 1336
	iW = m.G0
	N = iW - 32
	m.G0 = N
	fw = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if fw != 1 {
		goto ct
	}
	po = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	sV = *(*float64)(unsafe.Add(a, uint32(bb)))
	sW = *(*float64)(unsafe.Add(a, uint32(aB)))
	br = base.B2i32(po == 1) & base.F64_eq(sV, sW)
G:
	m.G0 = N + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = base.F64_convert_i32_s(br)
	goto l
ax:
	if ca == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pj
	iU = Fn2518(m, b+1384)
	a = m.M
	if iU == 0 {
		goto l
	}
	goto O
ct:
	dq = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dr = base.I32_wrap_i64(fw)
	if dr&-129 != 67 {
		goto cu
	}
	if dq&-129 == 67 {
		pp = *(*int64)(unsafe.Add(a, uint32(bb)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = pp
		pq = *(*int64)(unsafe.Add(a, uint32(bb)))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = pq
		pr = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(N))) = pr
		ps = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = ps
		iX = Fn2625(m, N+16, N)
		a = m.M
		br = iX
		goto G
	}
cu:
	if dr != dq {
		br = 0
		goto G
	}
	sX = *(*float64)(unsafe.Add(a, uint32(bb)))
	sY = *(*float64)(unsafe.Add(a, uint32(aB)))
	br = base.B2i32(base.I32_trunc_sat_f64_u(sX) == base.I32_trunc_sat_f64_u(sY))
	goto G
P:
	if aP == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
		iZ = 0
		i0 = *(*int32)(unsafe.Add(a, _consts[611]))
		i1 = Fn2512(m, iZ, 6)
		a = m.M
		i2 = *(*int32)(unsafe.Add(a, _consts[27]))
		ds = i1 + i2
		*(*int32)(unsafe.Add(a, uint32(ds)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(ds))) = i0 + 587
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pz
	Fn883(m, b+5472, b+1304, l1, b+1288, b+1272, b+1256)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto m
ay:
	if cb == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pv
	iY = Fn2518(m, b+1320)
	a = m.M
	if iY == 0 {
		goto m
	}
	goto P
az:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pE
	Fn1032(m, b+4064, b+1224)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	dt = b + 4064
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(aL)&9223372036854775807 {
		bH = 0
		goto cv
	}
	gj = float64(4.294967296e+09)
	ci = base.F64_copysign(base.F64_sub(aL, base.F64_mul(base.F64_trunc(base.F64_mul(aL, float64(2.3283064365386963e-10))), gj)), aL)
	if base.F64_lt(ci, float64(0)) != 0 {
		goto cw
	}
	gk = ci
cx:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gk))
cv:
	du = bH
	aC = bH
	goto aC
cw:
	gk = base.F64_add(ci, gj)
	goto cx
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[611]))
	i9 = Fn2512(m, i7, 6)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, _consts[27]))
	dv = i9 + ja
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(dv))) = i8 + 619
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = V
	pP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pS
	Fn895(m, b+5440, b+1144, l1, b+1128, b+1112, b+1096, b+1080)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	aF = f
	aG = h
	aH = i
	aI = aC
	goto n
W:
	fz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fz
	fA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fA
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pW
	bc = b + 1944
	aD = b + 1928
	jd = m.G0
	O = jd - 32
	m.G0 = O
	fB = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	if fB != 1 {
		goto cy
	}
	pX = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	sZ = *(*float64)(unsafe.Add(a, uint32(bc)))
	s0 = *(*float64)(unsafe.Add(a, uint32(aD)))
	bs = base.B2i32(pX == 1) & base.F64_eq(sZ, s0)
H:
	m.G0 = O + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = 2
	if bs != 0 {
		goto cz
	}
	gn = float64(1)
cA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = gn
	goto C
ch:
	if fy == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pU
	jc = Fn2518(m, b+1960)
	a = m.M
	if jc == 0 {
		goto C
	}
	goto W
cy:
	dw = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dx = base.I32_wrap_i64(fB)
	if dx&-129 != 67 {
		goto cB
	}
	if dw&-129 == 67 {
		pY = *(*int64)(unsafe.Add(a, uint32(bc)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = pY
		pZ = *(*int64)(unsafe.Add(a, uint32(bc)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = pZ
		p0 = *(*int64)(unsafe.Add(a, uint32(aD)))
		*(*int64)(unsafe.Add(a, uint32(O))) = p0
		p1 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = p1
		je = Fn2625(m, O+16, O)
		a = m.M
		bs = je
		goto H
	}
cB:
	if dx != dw {
		bs = 0
		goto H
	}
	s1 = *(*float64)(unsafe.Add(a, uint32(bc)))
	s2 = *(*float64)(unsafe.Add(a, uint32(aD)))
	bs = base.B2i32(base.I32_trunc_sat_f64_u(s1) == base.I32_trunc_sat_f64_u(s2))
	goto H
cz:
	gn = float64(0)
	goto cA
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = p6
	Fn2643(m, b+5472, b+1896, 87936, 1259504)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	fC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fC
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fD
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = p8
	bd = b + 1880
	aE = b + 1864
	jh = m.G0
	P = jh - 32
	m.G0 = P
	fE = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	if fE != 1 {
		goto cC
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	s3 = *(*float64)(unsafe.Add(a, uint32(bd)))
	s4 = *(*float64)(unsafe.Add(a, uint32(aE)))
	bt = base.B2i32(p9 == 1) & base.F64_eq(s3, s4)
I:
	m.G0 = P + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = 2
	if bt != 0 {
		goto cD
	}
	gr = float64(1)
cE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = gr
	goto D
ci:
	if cc == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = p4
	jf = Fn2518(m, b+1912)
	a = m.M
	if jf == 0 {
		goto D
	}
	goto X
cC:
	dy = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	dz = base.I32_wrap_i64(fE)
	if dz&-129 != 67 {
		goto cF
	}
	if dy&-129 == 67 {
		qa = *(*int64)(unsafe.Add(a, uint32(bd)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+24)) = qa
		qb = *(*int64)(unsafe.Add(a, uint32(bd)))
		*(*int64)(unsafe.Add(a, uint32(P)+16)) = qb
		qc = *(*int64)(unsafe.Add(a, uint32(aE)))
		*(*int64)(unsafe.Add(a, uint32(P))) = qc
		qd = *(*int64)(unsafe.Add(a, uint32(aE)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = qd
		ji = Fn2625(m, P+16, P)
		a = m.M
		bt = ji
		goto I
	}
cF:
	if dz != dy {
		bt = 0
		goto I
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(bd)))
	s6 = *(*float64)(unsafe.Add(a, uint32(aE)))
	bt = base.B2i32(base.I32_trunc_sat_f64_u(s5) == base.I32_trunc_sat_f64_u(s6))
	goto I
cD:
	gr = float64(0)
	goto cE
Y:
	if aP == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
		jk = 0
		jl = *(*int32)(unsafe.Add(a, _consts[611]))
		jm = Fn2512(m, jk, 6)
		a = m.M
		jn = *(*int32)(unsafe.Add(a, _consts[27]))
		dA = jm + jn
		*(*int32)(unsafe.Add(a, uint32(dA)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(dA))) = jl + 587
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = W
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = W
	qj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = qk
	Fn883(m, b+5472, b+1832, l1, b+1816, b+1800, b+1784)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto E
cj:
	if cd == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = qg
	jj = Fn2518(m, b+1848)
	a = m.M
	if jj == 0 {
		goto E
	}
	goto Y
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qp
	Fn1032(m, b+3936, b+1752)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	dB = b + 3936
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(aM)&9223372036854775807 {
		bI = 0
		goto cG
	}
	gu = float64(4.294967296e+09)
	cj = base.F64_copysign(base.F64_sub(aM, base.F64_mul(base.F64_trunc(base.F64_mul(aM, float64(2.3283064365386963e-10))), gu)), aM)
	if base.F64_lt(cj, float64(0)) != 0 {
		goto cH
	}
	gv = cj
cI:
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gv))
cG:
	dC = bI
	r = bI
	goto cn
cH:
	gv = base.F64_add(cj, gu)
	goto cI
co:
	js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	if js != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	Fn2532(m, 42, 67560)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto e
cJ:
	fG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fG
	fH = 4680966246093553664
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fG
	Fn1170(m, b+5200, b+1672, b+1656, 1683317157)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	if qA != 1 {
		goto cK
	}
	dD = b + 5200
cL:
	aN = *(*float64)(unsafe.Add(a, uint32(dD)))
	if base.F64_lt(base.F64_abs(aN), float64(9.223372036854776e+18)) == 0 {
		goto cM
	}
	dE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
	Q = h
cN:
	fI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_s(dE | 2)
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fI
	Fn1562(m, b+3904, b+1624, 90656, b+1608, 1259648, 1)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = qH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	qI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = qJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	qK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = qL
	Fn2643(m, b+5344, b+1592, 88008, 1260512)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784])))
	if qM != 1 {
		goto cO
	}
	dF = b + 5344
cP:
	aO = *(*float64)(unsafe.Add(a, uint32(dF)))
	if base.F64_lt(base.F64_abs(aO), float64(9.223372036854776e+18)) == 0 {
		goto cQ
	}
	dG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
	bu = f
cR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = 2
	if dG&10256 != 0 {
		goto cS
	}
	bx = float64(0)
cT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = bx
	gA = float64(0)
	if base.F64_gt(bx, gA)|base.F64_lt(bx, gA) != 0 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = 0
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	jz = 0
	jA = *(*int32)(unsafe.Add(a, _consts[611]))
	jB = Fn2512(m, jz, 6)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, _consts[27]))
	dH = jB + jC
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(dH))) = jA + 618
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = X
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = q0
	Fn896(m, b+5440, b+1560, l1, b+1544, b+1528, b+1512, b+1496, b+1480, b+1464, b+1448)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	aF = bu
	aG = Q
	aH = r
	aI = g
	goto n
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qC
	Fn1032(m, b+3872, b+1640)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	dD = b + 3872
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(aN)&9223372036854775807 {
		bJ = 0
		goto cV
	}
	gw = float64(4.294967296e+09)
	ck = base.F64_copysign(base.F64_sub(aN, base.F64_mul(base.F64_trunc(base.F64_mul(aN, float64(2.3283064365386963e-10))), gw)), aN)
	if base.F64_lt(ck, float64(0)) != 0 {
		goto cW
	}
	gx = ck
cX:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gx))
cV:
	dE = bJ
	Q = bJ
	goto cN
cW:
	gx = base.F64_add(ck, gw)
	goto cX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = qO
	Fn1032(m, b+3856, b+1576)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	dF = b + 3856
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(aO)&9223372036854775807 {
		bK = 0
		goto cY
	}
	gy = float64(4.294967296e+09)
	cl = base.F64_copysign(base.F64_sub(aO, base.F64_mul(base.F64_trunc(base.F64_mul(aO, float64(2.3283064365386963e-10))), gy)), aO)
	if base.F64_lt(cl, float64(0)) != 0 {
		goto cZ
	}
	gz = cl
c0:
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gz))
cY:
	dG = bK
	bu = bK
	goto cR
cZ:
	gz = base.F64_add(cl, gy)
	goto c0
cS:
	bx = float64(1)
	goto cT
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		bL = 0
		goto c1
	}
	gB = float64(4.294967296e+09)
	cm = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), gB)), ag)
	if base.F64_lt(cm, float64(0)) != 0 {
		goto c2
	}
	gC = cm
c3:
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gC))
c1:
	dI = bL
	dJ = bL
	goto aG
c2:
	gC = base.F64_add(cm, gB)
	goto c3
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = l
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		bM = 0
		goto c4
	}
	gD = float64(4.294967296e+09)
	cn = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), gD)), ah)
	if base.F64_lt(cn, float64(0)) != 0 {
		goto c5
	}
	gE = cn
c6:
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gE))
c4:
	dL = bM
	bN = bM
	goto as
c5:
	gE = base.F64_add(cn, gD)
	goto c6
am:
	dN = int32(rD)
	m.G0 = b
	dO = *(*int32)(unsafe.Add(a, uint32(dN+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = b + 3516
	dQ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if dQ == 0 {
		goto Z
	}
	if dP == 0 {
		goto Z
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if jN == dP {
		goto c7
	}
	bP = 0
c8:
	if bP != 0 {
		jO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[895])))
		jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
		jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[894])))
		jR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
		jS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[893])))
		jT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[578])))
		jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[892])))
		jV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
		jW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[891])))
		jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
		jY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890])))
		co = bP
		c = jX
		e = jY
		f = jW
		h = jV
		i = jU
		g = jT
		k = jS
		j = jR
		d = jQ
		ai = jP
		aj = jO
		cp = dO
		goto aa
	}
	Fn21(m, bO, dO)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	bP = dQ
	goto c8
}
func Fn971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g int64
	c = m.G0
	b = c - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(d-b) < 131073 {
		goto a
	}
	Fn935(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2048
	return
b:
	return
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, cy, b, a4, w, i, j, k, aw, K, S, ag, ax, a5, T, cz int32
	var r, a6, a7, ay, ah, cA, cB, cC, cD, q, cE, a8, ai, a9, ba, y int32
	var bb, bc, az, aj, cF, cG, cH, cI, ak, cJ, bd, al, be, A, bf, L int32
	var aA, aB, cK, cL, cM, bg, aC, aD, cN, cO, cP, bh, U, cQ, bi, bj int32
	var cR, cS, bk, aE, aF, V, bl, cT, cU, bm, cV, bn, cW, bo, bp, c int32
	var W, d, f, g, e, bq, h, cX, cY, X, br, bs, cZ, bt, bu, aG int32
	var am, c0, c1, c2, c3, Y, c4, bv, an, bw, ao, bx, c5, c6, c7, aH int32
	var by, c8, aI, aJ, ap, aK, l, n, aL, Z, bz, t, aM, o, N, c9 int32
	var da, db, bA, dc, dd, de, df, dg, dh, di, aN, aq, O, dj, dk, dl int32
	var bB, dm, dn, do, dp, z, aO, aa, ar, dq, dr, bC, bD, P, Q, ab int32
	var bE, aP, ds, dt, du, aQ, dv, dw, dx, dy, bF, dz, dA, bG, dB, aR int32
	var dC, dD, bH, u, bI, dE, dF, aS, aT, aU, as, x, bJ, dG, dH, bK int32
	var dI, dJ, dK, dL, bL, dM, dN, dO, s, bM, aV, dP, dQ, dR, dS, dT int32
	var at, dU, bN, bO, ac, ad, ae, dV, dW, dX, bP, bQ, bR, aW, dY, dZ int32
	var d0, d1, bS, d2, bT, bU, aX, bV, bW, d3, aY, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed int32
	var p, ee, ef, bX, bY, eg, eh, bZ, ei, ej, ek, B, C, b0, el, em int64
	var b1, en, eo, b2, b3, ep, eq, R, b4, b5, er, es, b6, b7, et, eu int64
	var ev, ew, ex, ey, ez, D, b8, eA, eB, eC, b9, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, ca, cb, eL, eM, aZ, eN, eO, eP, E, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var cc, fa, fb, fc, fd, cd, ce, fe, ff, fg, fh, cf, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, F int64
	var cg, fB, fC, au, fD, fE, fF, fG, fH, fI, ch, ci, fJ, fK, cj, ck int64
	var fL, fM, cl, fN, fO, fP, G, fQ, fR, H, cm, cn, fS, fT, fU, co int64
	var I, cp, fV, fW, fX, fY, cq, fZ, f0, a0, a1, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, cr, J, cs, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, av, gq, ct, cu, af, a2, cv float64
	var gr, gs, gt, cw, cx, gu, a3 float64
	_, _, _, _, _, _, _, _ = cQ, cS, cT, dt, dC, dN, dS, dW
	v = 0
	cy = m.G0
	b = cy - 1472
	m.G0 = b
	a4 = -1
	w = v
	i = v
	j = v
	k = v
	aw = v
	K = v
	S = v
	ag = v
	ax = v
	a5 = v
J:
	if a4 != 1 {
		goto K
	}
	c = w
	W = aw
	d = K
	f = S
	g = ag
	e = ax
	bq = a5
L:
	if bq != 0 {
		goto M
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b4
	b5 = 4675641311280234496
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	h = W & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b4
	Fn1170(m, b+1416, b+624, b+608, 1460139388)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	if base.I32_wrap_i64(b6) == 6 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2532(m, 42, 39368)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gf
	m.G0 = b + 1472
	return
O:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto b
a:
	d2 = int32(m.ExcTag)
	gd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if d2 == 0 {
		goto P
	}
	m.ExcPending = 1
Q:
	return
K:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = w
	T = aw & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = ax
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ef
	Fn1308(m, b+1176, b+752)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 72
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1176))
	r = base.I32_trunc_sat_f64_u(gg)
	*(*float64)(unsafe.Add(a, uint32(b)+1384)) = base.F64_convert_i32_u(r)
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = ag
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[901])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[57]))))
	ay = a6 * 12
	ah = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[58])))
	cA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	if uint32(cA) <= uint32(ah) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[58]))) = ah + a7
	cB = *(*int32)(unsafe.Add(a, _consts[60]))
	cC = 72
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(ah)>>4)))) = uint8(cC)
	q = ah
S:
	cE = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = a8 + q
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 4
	a9 = q + 16
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	base.MemoryFill(m, a8+a9, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 72
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bX
	bY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1368)) = base.F64_convert_i32_u(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	ba = 0
	Fn2609(m, q, ba, b+736)
	a = m.M
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(T)
	y = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = y
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[901])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[57]))))
	az = bb * 12
	aj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
	cF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[59])))
	if uint32(cF) <= uint32(aj) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58]))) = aj + bc
	cG = *(*int32)(unsafe.Add(a, _consts[60]))
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(aj)>>4)))) = uint8(cH)
	ak = aj
U:
	cJ = 0
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	al = bd + ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	be = ak + 16
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	base.MemoryFill(m, bd+be, int32(0), int32(32))
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = base.F64_convert_i32_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(T)
	A = b + 1360
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = A
	gh = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bZ
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ei
	Fn2609(m, base.I32_trunc_sat_f64_u(gh), 1, b+720)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	bf = 2
	L = base.B2i32(l3 == bf)
	if l3 != bf {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, _consts[27]))
	aB = aA + r
	cK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(cK) < 3 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(cL) <= 2 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	B = *(*int64)(unsafe.Add(a, uint32(aA+cM)+16))
	if B == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(B) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
i:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eo
	U = aA
X:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	gi = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b3
	Fn2609(m, base.I32_trunc_sat_f64_u(gi), 2, b+704)
	a = m.M
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eq
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	Fn2609(m, q, 3, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	cQ = 0
	bi = *(*int32)(unsafe.Add(a, _consts[896]))
	bj = bi + 1
	*(*int32)(unsafe.Add(a, _consts[896])) = bj
	cR = *(*int32)(unsafe.Add(a, _consts[897]))
	if bi < cR {
		bn = bj
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
	cS = 0
	bk = *(*int32)(unsafe.Add(a, _consts[896]))
	aE = *(*int32)(unsafe.Add(a, _consts[897]))
	if bk <= aE {
		bl = aE
		goto Y
	}
	aF = aE
Z:
	if aF != 0 {
		goto aa
	}
	V = 8
ab:
	if V < bk {
		aF = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[897])) = V
	bl = V
Y:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[898]))
	bm = Fn931(m, cU, bl*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[898])) = bm
	if bm != 0 {
		goto ac
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cD = Fn2534(m, a7, 72)
	a = m.M
	q = cD
	goto S
T:
	cI = Fn2534(m, bc, 72)
	a = m.M
	ak = cI
	goto U
h:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b1
	goto i
V:
	aC = *(*int32)(unsafe.Add(a, _consts[27]))
	aD = aC + r
	cN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(cN) < 2 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(cO) <= 1 {
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	C = *(*int64)(unsafe.Add(a, uint32(aC+cP)+8))
	if C == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(C) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
k:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = em
	U = aC
	goto X
W:
	if B&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = w
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
		bg = b + 1144
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto i
j:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b0
	goto k
ad:
	if C&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = w
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = r
		bh = b + 1128
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1128)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto k
x:
	cW = *(*int32)(unsafe.Add(a, _consts[898]))
	bo = cW + bn*164 + -164
	bp = b + 772
	if bp == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	c = U
	W = L
	d = A
	f = y
	g = q
	e = r
	bq = 0
	goto L
ac:
	cV = *(*int32)(unsafe.Add(a, _consts[896]))
	bn = cV
	goto x
aa:
	V = aF << 1
	goto ab
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = c + e
	dY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dY == 0 {
		goto af
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if dZ != 0 {
		goto ag
	}
af:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	goto b
c:
	if l3 == 3 {
		goto ah
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ga
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if h != 0 {
		goto ai
	}
	a3 = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = a3
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b))) = gc
	Fn1486(m, b+840, b, base.I32_trunc_sat_f64_s(a3))
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
ah:
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[896]))
	*(*int32)(unsafe.Add(a, _consts[896])) = dX + -1
	bP = ac
	bQ = ad
	bR = ae
	goto y
ak:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ch
	bG = 0
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	if ci == 72 {
		aS = bG
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fK
	Fn1543(m, b+920, b+592)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ck
	aR = b + 576
	dC = 0
	dD = m.G0
	bH = 48
	u = dD - bH
	m.G0 = u
	gr = *(*float64)(unsafe.Add(a, uint32(aR)))
	fL = *(*int64)(unsafe.Add(a, _consts[902]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, _consts[903]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fM
	bI = base.I32_trunc_sat_f64_u(gr)
	Fn2609(m, bI, 4, u+16)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[896]))
	dF = *(*int32)(unsafe.Add(a, _consts[904]))
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = base.F64_convert_i32_s(dE - dF)
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = cl
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cl
	fN = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u))) = fN
	Fn2609(m, bI, 5, u)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, _consts[902])) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, _consts[903])) = fP
	m.G0 = u + bH
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1352))
	aS = base.I32_trunc_sat_f64_u(gs)
al:
	aT = c + aS
	gt = *(*float64)(unsafe.Add(a, uint32(l0)))
	aU = c + base.I32_trunc_sat_f64_u(gt)
	as = bG
	x = 0
am:
	if ci != 72 {
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bJ <= x {
		goto l
	}
	if uint32(bJ) <= uint32(x) {
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(dG) <= uint32(x) {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	G = *(*int64)(unsafe.Add(a, uint32(c+dH+x<<3)))
	if G == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(G) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
n:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f0
	at = x + 1
o:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f8
	Fn1306(m, b+872, b+512, b+496, b+480, b+464, b+448, as, l3)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bN = as + 1
	if bN < as {
		goto ap
	}
	bO = bN
aq:
	as = bO
	x = at
	goto am
M:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[896]))
	*(*int32)(unsafe.Add(a, _consts[896])) = du + -1
	fz = *(*int64)(unsafe.Add(a, _consts[899]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fz
	fA = *(*int64)(unsafe.Add(a, _consts[900]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fA
	aQ = c + e
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(dv) < 3 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(dw) <= 2 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+dx)+16))
	if F == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(F) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
q:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fC
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	dz = W & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(dz)
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fG
	Fn1713(m, b+792, b+672, b+656, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bP = i
	bQ = j
	bR = k
	goto y
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b6
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+1320)) = gj
	gk = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(gk, float64(0)) != 0 {
		goto ak
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X&-129 == 67 {
		goto z
	}
	if X < 6 {
		goto z
	}
	gl = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = base.I32_trunc_sat_f64_u(gl)
	bs = 0
	if base.B2i32(X == 7)&base.B2i32(br == bs) == bs {
		goto as
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2532(m, 42, 39408)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[901])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[57]))))
	aG = bt * 12
	am = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[58])))
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[59])))
	if uint32(c0) <= uint32(am) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[58]))) = am + bu
	c1 = *(*int32)(unsafe.Add(a, _consts[60]))
	c2 = 72
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(am)>>4)))) = uint8(c2)
	Y = am
au:
	c4 = 0
	bv = *(*int32)(unsafe.Add(a, _consts[27]))
	an = bv + Y
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 4
	bw = Y + 16
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	base.MemoryFill(m, bv+bw, int32(0), int32(32))
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = base.F64_convert_i32_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	et = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = et
	Fn2609(m, g, 3, b+432)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ev
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao&-129 == 67 {
		goto A
	}
	if ao < 6 {
		goto A
	}
	gm = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = 0
	if base.B2i32(ao == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gm) == bx) == bx {
		goto av
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2532(m, 42, 31696)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto g
at:
	c3 = Fn2534(m, bu, 72)
	a = m.M
	Y = c3
	goto au
av:
	if ao != 33 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ex
	Fn1039(m, b+1096, b+400)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 72
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1096))
	aH = base.I32_trunc_sat_f64_u(gn)
	*(*float64)(unsafe.Add(a, uint32(b)+1288)) = base.F64_convert_i32_u(aH)
	by = c + aH
	c8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if c8 == 0 {
		ac = i
		ad = j
		ae = k
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = 0
	ap = c + aH
	aK = c + br
	l = i
	n = j
	aL = k
	av = float64(0)
	Z = aJ
	bz = by
	t = aJ
ay:
	if Z <= -1 {
		goto az
	}
	o = aL
	N = Z
aA:
	if 2147483646 < uint32(N) {
		goto B
	}
	if base.F64_ne(av, base.F64_convert_i32_u(N)) != 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(c9) <= uint32(N) {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(da) <= uint32(N) {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+db+N<<3)))
	if D == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(D) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
s:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eE
aC:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eG
	if base.B2i32(aI&-129 == 67)|(base.B2i32(aI < 6)|base.B2i32(aI == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gp) == aJ)) == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	Fn2532(m, 42, 37512)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto g
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ez
	Fn1177(m, b+1096, b+416, 3)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if base.F64_gt(av, float64(0)) != 0 {
		goto aE
	}
	aM = 0
aF:
	o = aM
	N = aM
	goto aA
aE:
	aM = -1
	goto aF
r:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b9
	goto s
B:
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1064)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b8
	Fn1152(m, l0, b+384, b+368)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aC
aB:
	if D&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		bA = b + 1080
		*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1080)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eK
	Fn1172(m, b+1256, b+352, b+336)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if df != 0 {
		goto aG
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1256))
	if base.I32_trunc_sat_f64_u(gq) == 0 {
		P = l
		Q = n
		ab = t
		goto d
	}
aG:
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	cb = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn1170(m, b+1048, b+320, b+304, -2091850227)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
	if 1 < uint64(aZ+-1) {
		goto aH
	}
	ct = *(*float64)(unsafe.Add(a, uint32(l0)))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto C
	}
	P = l
	Q = n
	ab = t
d:
	bE = Z + 1
	if bE < Z {
		goto aI
	}
	aP = bE
aJ:
	cv = base.F64_convert_i32_s(aP)
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(cv, base.F64_convert_i32_u(ds)) != 0 {
		l = P
		n = Q
		aL = o
		av = cv
		Z = aP
		bz = ap
		t = ab
		goto ay
	}
	ac = P
	ad = Q
	ae = o
	goto c
C:
	di = *(*int32)(unsafe.Add(a, uint32(b)+1280))
	if di != 1 {
		goto aK
	}
	switch X + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto aL
	case 5:
		goto aM
	default:
	}
	if X == 195 {
		goto D
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eX
	Fn1152(m, b+1000, b+176, b+160)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eZ
	z = n
t:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cd
	a2 = base.F64_convert_i32_s(t)
	if t <= -1 {
		goto aN
	}
	aa = l
	ar = t
aO:
	if 2147483646 < uint32(ar) {
		goto E
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(ar)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	Fn2609(m, Y, ar, b+96)
	a = m.M
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fh
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fy
	Fn1306(m, b+936, b+80, b+64, b+48, b+32, b+16, t, l3)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bC = t + 1
	if bC < t {
		goto aQ
	}
	bD = bC
aR:
	P = aa
	Q = z
	ab = bD
	goto d
aH:
	if aZ == 0 {
		P = l
		Q = n
		ab = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eP
	dh = Fn2518(m, b+288)
	a = m.M
	if dh == 0 {
		P = l
		Q = n
		ab = t
		goto d
	}
	goto C
F:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fd
	z = aq
	goto t
e:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fb
	goto F
u:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cc
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	Fn1117(m, b+1352, b+240, b+224)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	z = n
	goto t
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e3
	Fn1152(m, b+984, b+272, b+256)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e5
	z = n
	goto t
aM:
	af = *(*float64)(unsafe.Add(a, uint32(b)+1272))
	if base.F64_gt(af, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(af, float64(4.294967296e+09)) == 0 {
		goto G
	}
	aq = n
	O = base.I32_trunc_sat_f64_u(af)
aS:
	if 2147483646 < uint32(O) {
		goto H
	}
	if base.F64_ne(af, base.F64_convert_i32_u(O)) != 0 {
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(dj) <= uint32(O) {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(dk) <= uint32(O) {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+dl+O<<3)))
	if E == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(E) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if base.F64_gt(af, float64(0)) != 0 {
		goto aU
	}
	aN = 0
aV:
	aq = aN
	O = aN
	goto aS
aU:
	aN = -1
	goto aV
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eT
	Fn1152(m, b+1336, b+208, b+192)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto F
aT:
	if E&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		bB = b + 1016
		*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	if base.F64_gt(a2, float64(0)) != 0 {
		goto aW
	}
	aO = 0
aX:
	aa = aO
	ar = aO
	goto aO
aW:
	aO = -1
	goto aX
E:
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fm
	Fn1157(m, b+968, b+144, b+128, b+112)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto aP
aQ:
	bD = 2147483647
	goto aR
aI:
	aP = 2147483647
	goto aJ
p:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cg
	goto q
ar:
	if F&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		dy = W & 1
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(dy)
		bF = b + 824
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto q
m:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cq
	goto n
l:
	fU = *(*int64)(unsafe.Add(a, uint32(d)))
	if fU != 0 {
		goto aY
	}
	if aS == 0 {
		ac = i
		ad = j
		ae = k
		goto c
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	dN = 0
	dO = m.G0
	s = dO - 16
	m.G0 = s
	bM = *(*int32)(unsafe.Add(a, _consts[27]))
	gu = *(*float64)(unsafe.Add(a, _consts[903]))
	aV = bM + base.I32_trunc_sat_f64_u(gu)
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(dP) < 5 {
		goto aZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 4 < uint32(dQ) {
		goto a0
	}
aZ:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(s))) = co
f:
	dS = 0
	fV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, _consts[902])) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, _consts[903])) = fW
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fY
	Fn1014(m, b+856, b+528)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ac = i
	ad = j
	ae = k
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fR
	Fn1119(m, b+1208, b+560)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(dJ) < 3 {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(dK) <= 2 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c+dL)+16))
	if H == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(H) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
w:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	if 1 < uint64(cn+-1) {
		goto a2
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+888))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		at = x
		goto o
	}
	goto l
ao:
	if G&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		bK = b + 904
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto n
v:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	goto w
a1:
	if H&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
		bL = b + 888
		*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+888)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto w
a2:
	if cn == 0 {
		at = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(h)
	fS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fT
	dM = Fn2518(m, b+544)
	a = m.M
	if dM == 0 {
		at = x
		goto o
	}
	goto l
a0:
	dR = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	I = *(*int64)(unsafe.Add(a, uint32(bM+dR)+32))
	if I == 0 {
		cp = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = cp
		*(*int64)(unsafe.Add(a, uint32(s))) = cp
		goto f
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = I
		goto f
	}
	if I&4398046511104 != 0 {
		Fn2513(m, s, I)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto f
ap:
	bO = 2147483647
	goto aq
ai:
	a3 = float64(3)
	goto aj
ag:
	d0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	J = *(*int64)(unsafe.Add(a, uint32(c+d0)))
	if J == 0 {
		cs = 0
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = cs
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
		goto b
	}
	if !(18444492273895866367 < uint64(J)) {
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
		goto b
	}
	if J&4398046511104 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1468)) = e
	d1 = W & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1455)) = uint8(d1)
	bS = b + 776
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	goto b
P:
	bT = int32(gd)
	m.G0 = b
	bU = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = b + 772
	bW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bW == 0 {
		goto I
	}
	if bV == 0 {
		goto I
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if d3 == bV {
		goto a3
	}
	aY = 0
a4:
	if aY != 0 {
		d4 = *(*int32)(unsafe.Add(a, uint32(b)+1468))
		d5 = *(*int32)(unsafe.Add(a, uint32(b)+1464))
		d6 = *(*int32)(unsafe.Add(a, uint32(b)+1460))
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+1456))
		d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1455)))
		d9 = *(*int32)(unsafe.Add(a, uint32(b)+1448))
		ea = *(*int32)(unsafe.Add(a, uint32(b)+1444))
		eb = *(*int32)(unsafe.Add(a, uint32(b)+1440))
		ec = *(*int32)(unsafe.Add(a, uint32(b)+1436))
		a4 = aY
		w = d9
		i = ec
		j = eb
		k = ea
		aw = d8
		K = d7
		S = d6
		ag = d5
		ax = d4
		a5 = bU
		goto J
	}
	Fn21(m, aX, bU)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	aY = bW
	goto a4
}
